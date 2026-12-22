package httpapi

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/lnked/study/api/internal/auth"
	"github.com/lnked/study/api/internal/course"
	"github.com/lnked/study/api/internal/progress"
	"github.com/lnked/study/api/internal/runner"
	"github.com/lnked/study/api/internal/testdb"
	"github.com/lnked/study/api/internal/testgrade"
)

func TestCalculatorHTTP(t *testing.T) {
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
	signin := func(email string) *http.Cookie {
		must(service.Request(ctx, email))
		_, token, err := service.Verify(ctx, email, code)
		must(err)
		return login.cookie(token)
	}
	alice := signin(email)
	bob := signin("bob@example.test")
	user, err := service.Session(ctx, alice.Value)
	must(err)
	mux := New(catalog, login)
	request := func(cookie *http.Cookie, action, site string, body map[string]any) *httptest.ResponseRecorder {
		data, _ := json.Marshal(body)
		r := httptest.NewRequestWithContext(ctx, "POST", "/api/v1/projects/calculator/"+action, strings.NewReader(string(data)))
		r.Header.Set("Origin", site)
		r.Header.Set("Content-Type", "application/json")
		if cookie != nil {
			r.AddCookie(cookie)
		}
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, r)
		return w
	}
	send := func(action string, body map[string]any, status int) progress.Project {
		t.Helper()
		w := request(alice, action, origin, body)
		if w.Code != status || w.Header().Get("Cache-Control") != "no-store" {
			t.Fatalf("%s got %d want %d", action, w.Code, status)
		}
		var p progress.Project
		if status == 200 {
			must(json.Unmarshal(w.Body.Bytes(), &p))
			if len(p.Checks) != 8 || p.Mod != runner.CalculatorMod || p.Main != runner.CalculatorMain || p.Starter == "" {
				t.Fatal("project contract")
			}
		}
		return p
	}
	read := map[string]any{"email": email}
	if request(nil, "read", origin, read).Code != 401 || request(alice, "read", "https://wrong.test", read).Code != 403 {
		t.Fatal("missing auth or origin guard")
	}
	send("read", read, 200)
	for _, stage := range catalog.Modules[0].Stages[:5] {
		for _, lesson := range stage.Lessons {
			_, err = store.Open(ctx, user.ID, lesson.ID)
			must(err)
			must(store.Complete(ctx, user.ID, lesson.ID))
		}
		send("read", read, 200)
		for _, task := range course.Challenges(stage.ID, 1) {
			_, _, err = store.Submit(ctx, user.ID, stage.ID, progress.Attempt{TaskID: task.ID, Variant: 1}, task.Solution, testgrade.Reference(t, stage.ID, task))
			must(err)
		}
	}
	if _, err = store.Assessment(ctx, user.ID, "calculator"); !errors.Is(err, progress.ErrLocked) {
		t.Fatal("project accepted assessment")
	}
	if request(bob, "read", origin, read).Code != 403 || request(bob, "read", origin, map[string]any{"email": "bob@example.test"}).Code != 200 {
		t.Fatal("project leaked")
	}
	send("read", map[string]any{"email": "bob@example.test"}, 403)
	p := send("read", read, 200)
	if p.Source != p.Starter || p.Version != 0 || p.Passed {
		t.Fatal("invalid initial project")
	}
	save := func(source string, v int) map[string]any {
		return map[string]any{"email": email, "source": source, "version": v}
	}
	for _, bad := range []string{"{}", `{"calc":"a","parse":"b","main":"override"}`, strings.Repeat(" ", runner.MaxSource) + p.Starter} {
		send("save", save(bad, 0), 400)
	}
	initial := map[string]any{"email": email, "version": 0}
	send("submit", initial, 503)
	send("run", map[string]any{"email": email, "version": 0, "input": strings.Repeat("x", runner.MaxInput+1)}, 400)
	started := make(chan struct{})
	resume := make(chan struct{})
	const ok = "5.5\n-7\n-12\n4.5\nERROR\nERROR\nERROR\nERROR\n"
	login.RunCalculator = func(ctx context.Context, files runner.Files, input string) (runner.Result, error) {
		if input == "logout" {
			return runner.Result{}, service.Logout(ctx, alice.Value)
		}
		if input != progress.CalculatorInput() {
			return runner.Result{Status: "ok", Output: input}, nil
		}
		if files.Calc == "slow" {
			close(started)
			select {
			case <-resume:
			case <-ctx.Done():
				return runner.Result{}, ctx.Err()
			}
		}
		if files.Calc == "ready" || files.Calc == "slow" {
			return runner.Result{Status: "ok", Output: ok}, nil
		}
		return runner.Result{Status: "ok", Output: "ERROR\n"}, nil
	}
	mux = New(catalog, login)
	if send("submit", initial, 200).Passed {
		t.Fatal("starter passed")
	}
	for _, tc := range []struct{ action, status, want string }{
		{"run", "ok", "visible"}, {"submit", "ok", ""}, {"submit", "runtime_error", ""}, {"submit", "timeout", ""}, {"submit", "output_limit", ""}, {"submit", "compile_error", "visible"},
	} {
		guard := login
		guard.RunCalculator = func(context.Context, runner.Files, string) (runner.Result, error) {
			return runner.Result{Status: tc.status, Output: "visible"}, nil
		}
		mux = New(catalog, guard)
		body := map[string]any{"email": email, "version": 0}
		if tc.action == "run" {
			body["input"] = "input"
		}
		response := request(alice, tc.action, origin, body)
		var result map[string]any
		must(json.Unmarshal(response.Body.Bytes(), &result))
		if response.Code != 200 || result["status"] != tc.status || result["output"] != tc.want {
			t.Fatalf("incorrect output disclosure for %s / %s", tc.action, tc.status)
		}
	}
	mux = New(catalog, login)
	const slow = `{ "parse":"x", "calc":"slow" }`
	const ready = `{"parse":"x","calc":"ready"}`
	if got := send("save", save(slow, 0), 200); got.Version != 1 || got.Source != slow {
		t.Fatal("source not preserved")
	}
	send("save", save(ready, 0), 409)
	send("submit", initial, 409)
	pending := make(chan *httptest.ResponseRecorder, 2)
	go func() { pending <- request(alice, "submit", origin, map[string]any{"email": email, "version": 1}) }()
	select {
	case <-started:
	case <-ctx.Done():
		t.Fatal("runner stalled")
	}
	send("save", save(ready, 1), 200)
	close(resume)
	if (<-pending).Code != 409 || send("read", read, 200).Passed {
		t.Fatal("stale submission passed")
	}
	result := send("submit", map[string]any{"email": email, "version": 2}, 200)
	if !result.Passed || !result.Checks[0].Passed {
		t.Fatal("valid project did not pass")
	}
	for range 2 {
		go func() { pending <- request(alice, "save", origin, save(p.Starter, 2)) }()
	}
	a, b := (<-pending).Code, (<-pending).Code
	if !(a == 200 && b == 409 || a == 409 && b == 200) {
		t.Fatal("concurrent saves both succeeded or failed")
	}
	result = send("read", read, 200)
	if !result.Passed || result.Version != 3 || result.Checks[0].Passed {
		t.Fatal("credit lost or obsolete checks retained")
	}
	overview, err := store.Map(ctx, user.ID)
	must(err)
	if overview.Modules[0].Stages[5].Status != "completed" {
		t.Fatal("map missing credit")
	}
	send("run", map[string]any{"email": email, "version": 3, "input": "logout"}, 401)
	down, err := os.ReadFile("../progress/migrations/005_calculator.down.sql")
	must(err)
	_, err = db.Exec(ctx, string(down))
	must(err)
	var preserved bool
	must(db.QueryRow(ctx, `SELECT to_regclass('study_calculator') IS NULL AND (SELECT count(*) FROM study_assessments WHERE passed)=5`).Scan(&preserved))
	if !preserved {
		t.Fatal("project rollback damaged assessment data")
	}
}
