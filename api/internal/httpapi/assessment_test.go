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
	"time"

	"github.com/lnked/study/api/internal/auth"
	"github.com/lnked/study/api/internal/course"
	"github.com/lnked/study/api/internal/progress"
	"github.com/lnked/study/api/internal/runner"
	"github.com/lnked/study/api/internal/testdb"
)

func TestAssessmentHTTP(t *testing.T) {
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
	path := "/api/v1/stages/intro/assessment"
	mux := New(catalog, login)
	locale := ""
	request := func(action, body, site string, c *http.Cookie) *httptest.ResponseRecorder {
		method := "POST"
		if action == "" {
			method = "GET"
		}
		r := httptest.NewRequestWithContext(ctx, method, path+action, strings.NewReader(body))
		r.Header.Set("Origin", site)
		r.Header.Set("X-Study-Locale", locale)
		r.Header.Set("Content-Type", "application/json")
		if c != nil {
			r.AddCookie(c)
		}
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, r)
		return w
	}
	send := func(action, body string, status int) string {
		t.Helper()
		w := request(action, body, origin, cookie)
		if w.Code != status || w.Header().Get("Cache-Control") != "no-store" {
			t.Fatalf("%s got %d want %d", action, w.Code, status)
		}
		return w.Body.String()
	}
	payload := func(task progress.Task) string {
		b, _ := json.Marshal(map[string]any{"email": email, "taskId": task.ID, "variant": task.Variant, "source": task.Expected})
		return string(b)
	}
	const delayed = `{"email":"alice@example.test","taskId":"final","variant":1,"source":"delay"}`
	const reveal = `{"email":"alice@example.test","taskId":"final","variant":1,"level":4}`
	if request("", "", origin, nil).Code != 401 || request("/submit", delayed, "https://wrong.test", cookie).Code != 403 {
		t.Fatal("missing authentication or origin guard")
	}
	send("/submit", strings.Replace(delayed, "alice", "bob", 1), 403)
	send("/submit", strings.Replace(delayed, "delay", strings.Repeat("x", runner.MaxSource+1), 1), 400)
	send("/help", reveal, 403)
	for _, id := range []string{"print-line", "print-order"} {
		send("", "", 403)
		_, err := store.Open(ctx, user.ID, id)
		must(err)
		must(store.Complete(ctx, user.ID, id))
	}
	send("/submit", delayed, 503)
	started := make(chan struct{})
	resume := make(chan struct{})
	login.Run = func(ctx context.Context, source string) (runner.Result, error) {
		if source == "delay" {
			close(started)
			select {
			case <-resume:
			case <-ctx.Done():
				return runner.Result{}, ctx.Err()
			}
		}
		if source == "broken" {
			return runner.Result{Status: "compile_error", Output: "line 4"}, nil
		}
		return runner.Result{Status: "ok", Output: source}, nil
	}
	mux = New(catalog, login)
	get := func() progress.Assessment {
		t.Helper()
		body := send("", "", 200)
		if strings.Contains(strings.ToLower(body), "solution") || strings.Contains(strings.ToLower(body), "hints") {
			t.Fatal("private fields leaked")
		}
		var a progress.Assessment
		must(json.Unmarshal([]byte(body), &a))
		return a
	}
	a := get()
	locale = "en"
	english := get()
	if english.Tasks[0].Title != "Ticket" || english.Tasks[0].Expected != a.Tasks[0].Expected || english.Tasks[0].Starter != a.Tasks[0].Starter {
		t.Fatal("localized projection changed executable content")
	}
	var tip assessmentReply
	must(json.Unmarshal([]byte(send("/help", `{"email":"alice@example.test","taskId":"ticket","variant":1,"level":1}`, 200)), &tip))
	if !strings.Contains(tip.Text, "Count all lines") || tip.Assessment.Tasks[0].Title != "Ticket" || tip.Assessment.Tasks[0].Revealed {
		t.Fatal("invalid localized hint")
	}
	locale = ""
	if len(a.Tasks) != 10 || a.Required != 8 || a.Passed {
		t.Fatal("invalid assessment")
	}
	for i, original := range course.Challenges("intro", 1) {
		task := a.Tasks[i]
		if task.Kind == "" || task.Starter == "" || task.Feedback == "" || task.Kind != original.Kind || task.Starter != original.Starter || task.Feedback != original.Feedback {
			t.Fatalf("invalid starter or feedback: %s", task.ID)
		}
	}
	send("/retry", `{"email":"alice@example.test","taskId":"final","variant":1}`, 400)
	send("/help", strings.Replace(reveal, `"level":4`, `"level":5`, 1), 400)
	var reply assessmentReply
	must(json.Unmarshal([]byte(send("/submit", strings.Replace(delayed, "delay", "broken", 1), 200)), &reply))
	if reply.Status != "compile_error" || reply.Output == nil || reply.Correct != nil || reply.Assessment.Solved != 0 {
		t.Fatal("invalid failure")
	}
	pending := make(chan *httptest.ResponseRecorder, 2)
	go func() { pending <- request("/submit", delayed, origin, cookie) }()
	select {
	case <-started:
	case <-ctx.Done():
		t.Fatal("worker never started")
	}
	must(json.Unmarshal([]byte(send("/help", reveal, 200)), &reply))
	if reply.Text == "" || reply.Assessment.Tasks[9].Variant != 2 {
		t.Fatal("missing replacement")
	}
	close(resume)
	if w := <-pending; w.Code != 409 {
		t.Fatalf("stale worker result: %d", w.Code)
	}
	send("/submit", delayed, 409)
	send("/help", reveal, 409)
	a = get()
	for _, task := range a.Tasks[:2] {
		go func() { pending <- request("/submit", payload(task), origin, cookie) }()
	}
	for range 2 {
		if w := <-pending; w.Code != 200 {
			t.Fatalf("concurrent write: %d", w.Code)
		}
	}
	if get().Solved != 2 {
		t.Fatal("lost update")
	}
	for _, i := range []int{0, 2, 3, 4, 5, 9} {
		var verdict assessmentReply
		must(json.Unmarshal([]byte(send("/submit", payload(a.Tasks[i]), 200)), &verdict))
		if verdict.Correct == nil || !*verdict.Correct || verdict.Status != "ok" || verdict.Output == nil || *verdict.Output != a.Tasks[i].Expected {
			t.Fatal("wrong submission contract")
		}
	}
	if got := get(); got.Solved != 7 || got.Passed || !got.ControlPassed {
		t.Fatal("wrong 7/10 result")
	}
	send("/submit", payload(a.Tasks[6]), 200)
	if got := get(); got.Solved != 8 || !got.Passed {
		t.Fatal("wrong 8/10 result")
	}
	if _, err := store.Open(ctx, user.ID, "declare"); err != nil {
		t.Fatal(err)
	}
	task := a.Tasks[7]
	send("/help", fmt.Sprintf(`{"email":%q,"taskId":%q,"variant":1,"level":4}`, email, task.ID), 200)
	send("/retry", fmt.Sprintf(`{"email":%q,"taskId":%q,"variant":1}`, email, task.ID), 200)
	if got := get(); !got.Passed || got.Tasks[7].Variant != 2 {
		t.Fatal("retry changed credit")
	}
	// Submit to the next stage through the public HTTP boundary. Even when
	// the public output is right, a private failure must not grant credit.
	must(store.Complete(ctx, user.ID, "declare"))
	path = "/api/v1/stages/types/assessment"
	q := course.Challenges("types", 1)[0]
	data, _ := json.Marshal(map[string]any{"email": email, "taskId": q.ID, "variant": 1, "source": q.Solution})
	private := "private canary"
	login.Run = func(_ context.Context, source string) (runner.Result, error) {
		if source == q.Solution {
			return runner.Result{Status: "ok", Output: q.Expected}, nil
		}
		return runner.Result{Status: "ok", Output: private}, nil
	}
	mux = New(catalog, login)
	for _, expected := range []bool{false, true} {
		if expected {
			private = ""
			for _, c := range q.Cases {
				private += c.Expected
			}
		}
		response := send("/submit", string(data), 200)
		if strings.Contains(response, "private canary") || strings.Contains(strings.ToLower(response), `"cases"`) {
			t.Fatal("private data returned")
		}
		var result assessmentReply
		must(json.Unmarshal([]byte(response), &result))
		if result.Correct == nil || *result.Correct != expected || result.Assessment.Tasks[0].Solved != expected || result.Checks == nil || result.Checks.Total != len(q.Cases) || result.Output == nil || *result.Output != q.Expected {
			t.Fatal("incorrect private grade")
		}
	}
}
