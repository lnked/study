package httpapi

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/lnked/study/api/internal/auth"
	"github.com/lnked/study/api/internal/course"
	"github.com/lnked/study/api/internal/progress"
	"github.com/lnked/study/api/internal/runner"
	"github.com/lnked/study/api/internal/testdb"
)

func TestStudentHTTP(t *testing.T) {
	db := testdb.New(t)
	ctx := t.Context()
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	var code string
	service, err := auth.New(ctx, db, rand.Text()+rand.Text(), func(_ context.Context, _ string, c string) error { code = c; return nil })
	must(err)
	catalog := course.Catalog()
	store, err := progress.New(ctx, db, catalog)
	must(err)
	const origin = "http://127.0.0.1:5191"
	login := Login{Dev: true, Origin: origin, Service: service, Progress: store, Run: func(context.Context, string) (runner.Result, error) {
		return runner.Result{Status: "compile_error", Output: "secret diagnostic"}, nil
	}}
	mux := New(catalog, login)
	signin := func(email string) *http.Cookie {
		must(service.Request(ctx, email))
		_, token, err := service.Verify(ctx, email, code)
		must(err)
		return login.cookie(token)
	}
	alice, bob := signin("alice@example.test"), signin("bob@example.test")
	request := func(cookie *http.Cookie, path, body, site string, status int) string {
		t.Helper()
		r := httptest.NewRequest("POST", "/api/v1/"+path, strings.NewReader(body))
		r.Header.Set("Content-Type", "application/json")
		r.Header.Set("Origin", site)
		if cookie != nil {
			r.AddCookie(cookie)
		}
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, r)
		if w.Code != status || w.Header().Get("Cache-Control") != "no-store" {
			t.Fatalf("%s: got %d want %d", path, w.Code, status)
		}
		return w.Body.String()
	}
	const a = `{"email":"alice@example.test"}`
	const b = `{"email":"bob@example.test"}`
	student := func(action, fields string, status int) progress.Student {
		t.Helper()
		data := request(alice, "student/"+action, strings.TrimSuffix(a, "}")+fields+"}", origin, status)
		var s progress.Student
		if status == 200 {
			must(json.Unmarshal([]byte(data), &s))
		}
		return s
	}
	request(nil, "student/read", a, origin, 401)
	request(bob, "student/read", a, origin, 403)
	request(alice, "student/read", a, "https://wrong.test", 403)
	request(alice, "student/settings", `{"email":"alice@example.test","telegramId":"foreign"}`, origin, 400)
	empty := student("read", "", 200)
	if empty.Notes == nil || empty.Bookmarks == nil || empty.Skills == nil || empty.Activity == nil || empty.Reviews == nil || empty.Settings.Weekdays == nil || empty.Settings.EmailEnabled || empty.Settings.Theme != "system" {
		t.Fatal("missing empty arrays or unsafe defaults")
	}
	const place = `,"lessonId":"print-line","step":0`
	const create = place + `,"id":0,"text":"<script>alert(1)</script>"`
	student("note", create, 403)
	request(alice, "lessons/print-line/open", a, origin, 200)
	request(bob, "lessons/print-line/open", b, origin, 200)
	student("note", strings.Replace(create, `"step":0`, `"step":9999`, 1), 400)
	notes := student("note", create, 200).Notes
	if len(notes) != 1 || notes[0].Text != "<script>alert(1)</script>" {
		t.Fatal("note text changed")
	}
	if strings.Contains(request(alice, "student/read", a, origin, 200), "<script>") {
		t.Fatal("raw markup in JSON")
	}
	id := fmt.Sprintf(`,"id":%d`, notes[0].ID)
	edit := id + place + `,"text":"changed"`
	request(bob, "student/note", strings.TrimSuffix(b, "}")+edit+"}", origin, 404)
	request(bob, "student/delete", strings.TrimSuffix(b, "}")+id+"}", origin, 404)
	if got := student("note", edit, 200).Notes; len(got) != 1 || got[0].Text != "changed" {
		t.Fatal("edit failed")
	}
	for range 2 {
		if len(student("bookmark", place+`,"enabled":true`, 200).Bookmarks) != 1 {
			t.Fatal("duplicate bookmark")
		}
	}
	if strings.Contains(request(bob, "student/read", b, origin, 200), "print-line") {
		t.Fatal("shared library")
	}
	if len(student("bookmark", place+`,"enabled":false`, 200).Bookmarks) != 0 || len(student("delete", id, 200).Notes) != 0 {
		t.Fatal("deletion failed")
	}
	const settings = `,"theme":"dark","timezone":"Europe/Moscow","time":"19:02","weekdays":[1,4],"emailEnabled":true`
	student("settings", settings, 400)
	student("settings", settings+`,"revision":null`, 400)
	student("settings", settings+`,"revision":-1`, 400)
	student("settings", settings+`,"revision":1`, 409)
	if enabled := student("settings", settings+`,"revision":0`, 200).Settings; !enabled.EmailEnabled || enabled.Revision != 1 {
		t.Fatal("email opt-in lost")
	}
	student("settings", settings+`,"revision":0`, 409)
	const oldForm = settings + `,"revision":1`
	student("settings", strings.Replace(oldForm, "Europe/Moscow", "Fake/Zone", 1), 400)
	student("settings", strings.Replace(oldForm, "[1,4]", "[]", 1), 400)
	student("settings", strings.Replace(oldForm, "true", "false", 1), 200)
	// A second tab still has email enabled and only intended to change the theme.
	student("settings", strings.Replace(oldForm, "dark", "light", 1), 409)
	if got := student("read", "", 200).Settings; got.EmailEnabled || got.Revision != 2 || got.Theme != "dark" {
		t.Fatal("stale tab changed subscription or theme")
	}
	request(alice, "lessons/print-line/check", `{"email":"alice@example.test","source":"bad code"}`, origin, 200)
	data := request(alice, "student/history", a, origin, 200)
	var h progress.Attempts
	must(json.Unmarshal([]byte(data), &h))
	if len(h.Attempts) != 1 || h.Attempts[0].Source != "bad code" || h.Attempts[0].Version != catalog.Version || h.Attempts[0].Status != "compile_error" || strings.Contains(data, "diagnostic") {
		t.Fatal("wrong history")
	}
	if request(bob, "student/history", b, origin, 200) != "{\"attempts\":[],\"more\":false}\n" {
		t.Fatal("history leaked")
	}
	student("review", `,"stageId":"intro","interval":1`, 409)
}
