package httpapi

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"github.com/lnked/study/api/internal/auth"
	"github.com/lnked/study/api/internal/course"
	"github.com/lnked/study/api/internal/progress"
	"github.com/lnked/study/api/internal/runner"
	"github.com/lnked/study/api/internal/runnerclient"
	"github.com/lnked/study/api/internal/testdb"
	"github.com/lnked/study/api/internal/testgrade"
)

func TestProgress(t *testing.T) {
	db := testdb.New(t)
	ctx := t.Context()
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
	const origin = "https://study.test"
	login := Login{Origin: origin, Service: service, Progress: store}
	mux := New(catalog, login)
	signin := func(email string) *http.Cookie {
		t.Helper()
		must(service.Request(ctx, email))
		_, token, err := service.Verify(ctx, email, code)
		must(err)
		return login.cookie(token)
	}
	send := func(cookie *http.Cookie, method, path, body, site string, status int) string {
		t.Helper()
		req := httptest.NewRequest(method, "/api/v1/"+path, strings.NewReader(body))
		req.Header.Set("Origin", site)
		req.Header.Set("Content-Type", "application/json")
		if cookie != nil {
			req.AddCookie(cookie)
		}
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, req)
		if w.Code != status || w.Header().Get("Cache-Control") != "no-store" {
			t.Fatalf("%s %s got %d want %d", method, path, w.Code, status)
		}
		return w.Body.String()
	}
	request := func(cookie *http.Cookie, method, path string, status int) string {
		t.Helper()
		body := "{}"
		if method == "POST" && cookie != nil {
			user, err := service.Session(ctx, cookie.Value)
			must(err)
			data, err := json.Marshal(map[string]string{"email": user.Email})
			must(err)
			body = string(data)
		}
		return send(cookie, method, path, body, origin, status)
	}
	overview := func(cookie *http.Cookie) progress.Overview {
		t.Helper()
		var result progress.Overview
		must(json.Unmarshal([]byte(request(cookie, "GET", "progress", 200)), &result))
		return result
	}
	const a = "alice@example.test"
	alice := signin(a)
	account, err := service.Session(ctx, alice.Value)
	must(err)
	passStage := func(stage string) {
		t.Helper()
		var result progress.Assessment
		for _, task := range course.Challenges(stage, 1) {
			result, _, err = store.Submit(ctx, account.ID, stage, progress.Attempt{TaskID: task.ID, Variant: 1}, task.Solution, testgrade.Reference(t, stage, task))
			must(err)
		}
		if !result.Passed {
			t.Fatal("assessment not passed")
		}
	}
	bob := signin("bob@example.test")
	request(nil, "GET", "progress", 401)
	request(nil, "POST", "lessons/print-line/open", 401)
	request(alice, "GET", "lessons/print-line", 403)
	request(alice, "POST", "lessons/print-line/complete", 403)
	request(alice, "POST", "lessons/unknown/open", 404)
	request(alice, "GET", "lessons/declare", 403)
	request(alice, "POST", "lessons/declare/complete", 403)
	initial := overview(alice)
	stages := initial.Modules[0].Stages
	if initial.LastLessonID != "" || len(initial.Modules) != 7 || len(stages[0].Lessons) != 2 || !stages[5].Project {
		t.Fatal("incorrect initial access")
	}
	for _, module := range initial.Modules {
		for _, stage := range module.Stages {
			if stage.Status != "available" || stage.Reason != "" || (!stage.Project && len(stage.Lessons) == 0) {
				t.Fatalf("stage %s unavailable", stage.ID)
			}
		}
	}
	last := initial.Modules[len(initial.Modules)-1]
	finalStage := last.Stages[len(last.Stages)-1]
	id := finalStage.Lessons[0].ID
	request(alice, "GET", "stages/"+finalStage.ID+"/assessment", 403)
	request(alice, "POST", "lessons/"+id+"/open", 200)
	request(alice, "GET", "lessons/"+id, 200)
	request(alice, "POST", "lessons/"+id+"/complete", 204)
	request(alice, "GET", "stages/"+finalStage.ID+"/assessment", 200)
	passStage(finalStage.ID)
	skipped := overview(alice)
	if skipped.Modules[len(initial.Modules)-1].Stages[len(last.Stages)-1].Status != "completed" {
		t.Fatal("late stage did not keep its own credit")
	}
	if skipped.LastLessonID != id || skipped.Modules[0].Stages[0].Lessons[0].Completed || skipped.Modules[0].Stages[0].Status != "available" {
		t.Fatal("jump changed earlier progress or lost position")
	}
	const practice = "lessons/print-line/practice"
	const correct = `{"choice":1}`
	send(nil, "POST", practice, correct, origin, 401)
	send(alice, "POST", practice, correct, origin, 403)
	send(alice, "POST", "lessons/loop-sum/practice", correct, origin, 403)
	send(alice, "POST", "lessons/unknown/practice", correct, origin, 404)
	send(alice, "POST", "lessons/print-line/open", "{}", origin, 403)
	send(bob, "POST", "lessons/print-line/open", `{"email":"alice@example.test"}`, origin, 403)
	body := request(alice, "POST", "lessons/print-line/open", 200)
	send(alice, "POST", "lessons/print-line/complete", `{"email":"bob@example.test"}`, origin, 403)
	var payload map[string]any
	must(json.Unmarshal([]byte(body), &payload))
	if len(payload) != 5 || payload["id"] != "print-line" || payload["completed"] != false || payload["text"] == nil || payload["title"] == nil {
		t.Fatal("unexpected lesson projection")
	}
	walk := payload["walkthrough"].(map[string]any)
	exercise := walk["exercise"].(map[string]any)
	guide, ok := walk["guide"].(map[string]any)
	if !ok || guide["id"] != "print-line" || guide["example"] == nil || guide["sections"] == nil || guide["answer"] != nil {
		t.Fatal("missing or unexpected lesson guide")
	}
	if len(walk) != 6 || len(exercise) != 2 || exercise["question"] == nil || exercise["choices"] == nil || walk["steps"].([]any)[0].(map[string]any)["variables"] == nil {
		t.Fatal("private fields leaked or missing walkthrough content")
	}
	notes, ok := walk["readingNotes"].(map[string]any)
	if !ok || len(notes) != 6 {
		t.Fatal("expected exactly six reading note locales")
	}
	lesson, err := store.Read(ctx, account.ID, "print-line")
	must(err)
	for _, locale := range []string{"en", "es", "pt-BR", "de", "fr", "zh-CN"} {
		text, ok := notes[locale].(string)
		if !ok || strings.TrimSpace(text) == "" || text != lesson.Walkthrough.ReadingNotes[locale] {
			t.Fatalf("missing or incorrect print-line reading note for %s", locale)
		}
	}
	if got := request(alice, "GET", "lessons/print-line", 200); got != body {
		t.Fatal("read and open differ")
	}
	const run = "lessons/print-line/run"
	const check = "lessons/print-line/check"
	const source = `{"source":"example"}`
	send(alice, "POST", run, source, origin, 503)
	calls := 0
	login.Run = func(_ context.Context, src string) (runner.Result, error) {
		calls++
		switch src {
		case "busy":
			return runner.Result{}, runnerclient.ErrBusy
		case "example":
			return runner.Result{Status: "ok", Output: "Привет, Go!\n"}, nil
		default:
			return runner.Result{Status: "ok", Output: "wrong"}, nil
		}
	}
	mux = New(catalog, login)
	send(alice, "POST", run, source, origin, 503)
	login.ProductionRunner = true
	login.AdminEmail = "alice@example.test"
	mux = New(catalog, login)
	send(nil, "POST", run, source, origin, 401)
	send(alice, "POST", run, source, "https://other.test", 403)
	send(alice, "POST", "student/workspace", `{"action":"studio","email":"alice@example.test"}`, origin, 403)
	send(alice, "POST", run, source, origin, 200)
	if calls != 1 {
		t.Fatal("unexpected production runner calls")
	}
	calls = 0
	login.ProductionRunner = false
	login.Dev = true
	// The same server-side session is now addressed by the local cookie name.
	mux = New(catalog, login)
	local := login.cookie(alice.Value)
	send(nil, "POST", run, source, origin, 401)
	send(local, "POST", run, source, "https://other.test", 403)
	send(local, "POST", "lessons/declare/run", source, origin, 403)
	send(login.cookie(bob.Value), "POST", check, source, origin, 403)
	for _, bad := range []string{"{}", `{"source":" "}`, `{"source":"x","expected":"x"}`, `{"source":"` + strings.Repeat("я", 16385) + `"}`} {
		send(local, "POST", run, bad, origin, 400)
	}
	if calls != 0 {
		t.Fatal("invalid job reached runner")
	}
	send(local, "POST", run, `{"source":"`+strings.Repeat("я", 16384)+`"}`, origin, 200)
	send(local, "POST", run, `{"source":"busy"}`, origin, 429)
	if !strings.Contains(send(local, "POST", run, source, origin, 200), "Привет") {
		t.Fatal("missing output")
	}
	send(local, "POST", check, source, origin, 403)
	for in, correct := range map[string]bool{`{"email":"alice@example.test","source":"example"}`: true, `{"email":"alice@example.test","source":"other"}`: false} {
		var result map[string]any
		must(json.Unmarshal([]byte(send(local, "POST", check, in, origin, 200)), &result))
		const expected = "Привет, Go!\n"
		output := "wrong"
		if correct {
			output = expected
		}
		if len(result) != 5 || result["status"] != "ok" || result["correct"] != correct || result["expected"] != expected || result["input"] != "" || result["output"] != output {
			t.Fatal("wrong verdict or unexpected data")
		}
	}
	login.Dev = false
	mux = New(catalog, login)
	send(alice, "POST", practice, correct, "https://other.test", 403)
	send(bob, "POST", practice, correct, origin, 403)
	for _, bad := range []string{"{}", "null", `{"choice":null}`, `{"choice":-1}`, `{"choice":3}`, `{"choice":"0"}`, `{"choice":0.2}`, `{"choice":0,"answer":1}`} {
		send(alice, "POST", practice, bad, origin, 400)
	}
	for input, want := range map[string]bool{correct: true, `{"choice":0}`: false} {
		var result map[string]any
		must(json.Unmarshal([]byte(send(alice, "POST", practice, input, origin, 200)), &result))
		feedback, _ := result["feedback"].(string)
		if len(result) != 2 || result["correct"] != want || feedback == "" {
			t.Fatal("invalid practice feedback")
		}
	}
	if overview(alice).Modules[0].Stages[0].Lessons[0].Completed {
		t.Fatal("practice changed completion")
	}
	request(alice, "POST", "lessons/print-line/complete", 204)
	request(alice, "POST", "lessons/declare/open", 200)
	request(alice, "POST", "lessons/print-order/open", 200)
	request(alice, "GET", "lessons/print-line", 200)
	send(alice, "POST", practice, correct, origin, 200)
	request(alice, "POST", "lessons/print-line/complete", 204)
	if overview(alice).LastLessonID != "print-order" {
		t.Fatal("read or duplicate changed position")
	}
	request(alice, "POST", "lessons/print-order/complete", 204)
	request(alice, "POST", "lessons/declare/open", 200)
	passStage("intro")
	stages = overview(alice).Modules[0].Stages
	if stages[0].Status != "completed" || stages[1].Status != "available" {
		t.Fatal("next stage not available")
	}
	request(alice, "POST", "lessons/declare/open", 200)
	request(bob, "GET", "lessons/declare", 403)
	request(bob, "GET", "lessons/print-line", 403)
	if overview(bob).LastLessonID != "" {
		t.Fatal("progress shared between users")
	}
	must(service.Logout(ctx, alice.Value))
	request(alice, "GET", "progress", 401)
	_, err = db.Exec(ctx, "UPDATE study_codes SET sent_at=now()-interval '61 seconds' WHERE email=$1", a)
	must(err)
	again := signin(a)
	if overview(again).LastLessonID != "declare" {
		t.Fatal("position lost after login")
	}
	request(again, "GET", "lessons/declare", 200)
	body = request(again, "POST", "lessons/print-line/open", 200)
	if !strings.Contains(body, `"completed":true`) || overview(again).LastLessonID != "print-line" {
		t.Fatal("reopen lost completion or position")
	}
	request(again, "POST", "lessons/declare/complete", 204)
	passStage("types")
	request(again, "POST", "lessons/loop-sum/open", 200)
	request(again, "POST", "lessons/compare/open", 200)
	request(again, "POST", "lessons/compare/complete", 204)
	passStage("conditions")
	request(again, "POST", "lessons/loop-sum/open", 200)
	send(again, "POST", "lessons/loop-sum/practice", correct, origin, 200)
	down, err := os.ReadFile("../progress/migrations/003_drafts.down.sql")
	must(err)
	_, err = db.Exec(ctx, string(down))
	must(err)
	if overview(again).LastLessonID != "loop-sum" {
		t.Fatal("draft rollback lost progress")
	}
	if body := send(again, "POST", "lessons/print-line/help", `{"email":"alice@example.test","level":4}`, origin, 503); body != "" {
		t.Fatal("solution returned despite failed recording")
	}
	if _, err := progress.New(ctx, db, catalog); err != nil {
		t.Fatal(err)
	}
	if overview(again).LastLessonID != "loop-sum" {
		t.Fatal("draft migration lost progress")
	}
	down, err = os.ReadFile("../progress/migrations/002_progress.down.sql")
	must(err)
	_, err = db.Exec(ctx, string(down))
	must(err)
	var removed bool
	must(db.QueryRow(ctx, "SELECT to_regclass('study_progress') IS NULL").Scan(&removed))
	if !removed {
		t.Fatal("rollback left progress table")
	}
	request(again, "GET", "auth/session", 200)
}
