package httpapi

import (
	"context"
	"crypto/rand"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/lnked/study/api/internal/auth"
	"github.com/lnked/study/api/internal/course"
	"github.com/lnked/study/api/internal/progress"
	"github.com/lnked/study/api/internal/runner"
	"github.com/lnked/study/api/internal/testdb"
)

func TestWorkspaceHTTP(t *testing.T) {
	db := testdb.New(t)
	ctx, cancel := context.WithTimeout(t.Context(), 20*time.Second)
	defer cancel()
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	var code string
	service, err := auth.New(ctx, db, rand.Text()+rand.Text(), func(_ context.Context, _ string, value string) error { code = value; return nil })
	must(err)
	catalog := course.Catalog()
	store, err := progress.New(ctx, db, catalog)
	must(err)
	const origin = "http://127.0.0.1:5191"
	const email = "alice@example.test"
	login := Login{Dev: true, Origin: origin, Service: service, Progress: store}
	must(service.Request(ctx, email))
	_, token, err := service.Verify(ctx, email, code)
	must(err)
	user, err := service.Session(ctx, token)
	must(err)
	cookie := login.cookie(token)
	mux := New(catalog, login)
	post := func(body string, status int) string {
		t.Helper()
		r := httptest.NewRequestWithContext(ctx, "POST", "/api/v1/student/workspace", strings.NewReader(body))
		r.Header.Set("Content-Type", "application/json")
		r.Header.Set("Origin", origin)
		r.AddCookie(cookie)
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, r)
		if w.Code != status || w.Header().Get("Cache-Control") != "no-store" {
			t.Fatalf("expected %d, got %d: %s", status, w.Code, body)
		}
		return w.Body.String()
	}
	const prefix = `{"email":"alice@example.test","action":"`
	const studio = prefix + `studio","lesson":"print-line","locale":"ru"`
	const read = prefix + `supplement","lesson":"print-line","locale":"ru"`
	post(`{"email":"other@example.test","action":"stats"}`, 403)
	post(studio+"}", 403)
	post(read+"}", 403)
	_, err = store.Open(ctx, user.ID, "print-line")
	must(err)
	login.AdminEmail = email
	mux = New(catalog, login)
	post(studio+`,"edition":{"revision":0,"material":{"text":"draft"}}}`, 200)
	post(studio+`,"edition":{"revision":0,"material":{"text":"stale"}}}`, 409)
	if strings.Contains(post(read+"}", 200), "draft") {
		t.Fatal("draft leaked")
	}
	post(studio+`,"edition":{"revision":1,"published":true,"material":{"text":"hello","question":"q","answer":"secret","explanation":"reason"}}}`, 200)
	post(studio+`,"edition":{"revision":2,"material":{"text":"private"}}}`, 200)
	body := post(read+"}", 200)
	if !strings.Contains(body, "hello") || strings.Contains(body, "secret") || strings.Contains(body, "reason") {
		t.Fatal(body)
	}
	post(read+`,"input":"secret","revision":1}`, 409)
	if !strings.Contains(post(read+`,"input":"secret","revision":2}`, 200), `"correct":true`) {
		t.Fatal("answer rejected")
	}
	const custom = studio + `,"edition":{"revision":3,"published":true,"material":{"exercises":[{"title":"Double","prompt":"Return double","starter":"start","reference":"private code","cases":[{"input":"hidden input","expected":"hidden output"}]}]}}}`
	post(custom, 503)
	login.RunJob = func(ctx context.Context, j runner.Job) (runner.Result, error) {
		if j.Input != "hidden input" {
			t.Fatal("wrong test case")
		}
		if j.Source == "private code" || j.Source == "pass" {
			return runner.Result{Status: "ok", Output: "hidden output\n"}, nil
		}
		return runner.Result{Status: "compile_error", Output: j.Input}, nil
	}
	mux = New(catalog, login)
	post(strings.Replace(custom, "private code", "invalid", 1), 400)
	post(custom, 200)
	login.AdminEmail = ""
	mux = New(catalog, login)
	post(custom, 403)
	body = post(read+"}", 200)
	if !strings.Contains(body, "Double") || strings.Contains(body, "hidden") || strings.Contains(body, "private code") || strings.Contains(body, "reference") {
		t.Fatal(body)
	}
	const submit = prefix + `exercise","lesson":"print-line","locale":"ru","revision":4,"index":0,"logic":"pass"}`
	post(strings.Replace(submit, `"revision":4`, `"revision":3`, 1), 409)
	post(strings.Replace(submit, `"index":0`, `"index":-1`, 1), 404)
	if !strings.Contains(post(submit, 200), `"passed":1`) {
		t.Fatal("correct solution rejected")
	}
	body = post(strings.Replace(submit, "pass", "fail", 1), 200)
	if strings.Contains(body, "hidden") || !strings.Contains(body, "compile_error") {
		t.Fatal(body)
	}
	post(prefix+`format","logic":"package main\nfunc main(){}"}`, 200)
	post(prefix+`format","logic":"??? "}`, 422)
	post(prefix+`load","stage":"backend"}`, 200)
	post(prefix+`save","stage":"intro","task":"final","logic":null}`, 400)
	post(prefix+`save","stage":"contacts","logic":"partial"}`, 400)
	post(prefix+`check","stage":"contacts","logic":"partial","model":null}`, 400)
	post(prefix+`goal","target":31}`, 400)
	post(prefix+`goal","target":5}`, 200)
	if !strings.Contains(post(prefix+`stats"}`, 200), `"target":5`) {
		t.Fatal("goal lost")
	}
	if strings.Contains(post(prefix+`exam"}`, 200), "correct") {
		t.Fatal("answers leaked")
	}
	if got := post(prefix+`certificate","answers":[1,0,2,1,0,0,0]}`, 422); !strings.Contains(got, "sql-lab") || !strings.Contains(got, "context-lab") || strings.Contains(got, "declare") || strings.Contains(got, "correct") {
		t.Fatal(got)
	}
	post(prefix+`certificate","answers":[1]}`, 422)
	post(prefix+`certificate","answers":[1,null,2,1,null,2,1]}`, 422)
	post(prefix+`certificate","answers":[1,0,2,1,0,2,1]}`, 403)
	post(prefix+`certificate","alternate":true,"answers":[1,0,2,1,0,2,1]}`, 422)
	post(prefix+`certificate","alternate":true,"answers":[2,1,0,2,1,0,2]}`, 403)
	post(prefix+`erase","confirm":"other@example.test"}`, 400)
	post(prefix+`erase","confirm":"alice@example.test"}`, 200)
	post(prefix+`stats"}`, 401)
	var n int
	must(db.QueryRow(ctx, "SELECT count(*) FROM study_goals").Scan(&n))
	if n != 0 {
		t.Fatal("orphaned goal")
	}
}
