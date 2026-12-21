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

func TestDrafts(t *testing.T) {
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
	c := course.Catalog()
	store, err := progress.New(ctx, db, c)
	must(err)
	const origin = "https://study.test"
	login := Login{Origin: origin, Service: service, Progress: store}
	mux := New(c, login)
	signin := func(email string) *http.Cookie {
		t.Helper()
		must(service.Request(ctx, email))
		_, token, err := service.Verify(ctx, email, code)
		must(err)
		return login.cookie(token)
	}
	alice := signin("alice@example.test")
	bob := signin("bob@example.test")
	post := func(cookie *http.Cookie, path, body, site string) *httptest.ResponseRecorder {
		r := httptest.NewRequest("POST", "/api/v1/lessons/"+path, strings.NewReader(body))
		r.Header.Set("Content-Type", "application/json")
		r.Header.Set("Origin", site)
		if cookie != nil {
			r.AddCookie(cookie)
		}
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, r)
		return w
	}
	send := func(cookie *http.Cookie, path, body string, status int) string {
		t.Helper()
		w := post(cookie, path, body, origin)
		if w.Code != status || w.Header().Get("Cache-Control") != "no-store" {
			t.Fatalf("%s got %d want %d", path, w.Code, status)
		}
		return w.Body.String()
	}
	const (
		read    = "print-line/draft/read"
		save    = "print-line/draft"
		help    = "print-line/help"
		account = `{"email":"alice@example.test"}`
		initial = `{"email":"alice@example.test","source":"","version":0}`
		reveal  = `{"email":"alice@example.test","level":4}`
	)
	for path, body := range map[string]string{read: account, save: initial, help: reveal} {
		send(nil, path, body, 401)
		send(alice, path, body, 403)
		send(bob, path, body, 403)
		send(alice, strings.Replace(path, "print-line", "declare", 1), body, 403)
		send(alice, strings.Replace(path, "print-line", "unknown", 1), body, 404)
	}
	send(alice, "print-line/open", account, 200)
	send(bob, "print-line/open", `{"email":"bob@example.test"}`, 200)
	for path, body := range map[string]string{read: account, save: initial, help: reveal} {
		send(bob, path, body, 403)
		if post(alice, path, body, "https://wrong.test").Code != 403 {
			t.Fatalf("%s accepted foreign origin", path)
		}
	}
	decode := func(body string) progress.Draft {
		t.Helper()
		var draft progress.Draft
		must(json.Unmarshal([]byte(body), &draft))
		return draft
	}
	if decode(send(alice, read, account, 200)) != (progress.Draft{}) {
		t.Fatal("expected missing draft")
	}
	for _, invalid := range []string{
		`{"email":"alice@example.test","version":0}`, `{"email":"alice@example.test","source":""}`,
		`{"email":"alice@example.test","source":null,"version":0}`, `{"email":"alice@example.test","source":"","version":-1}`,
		`{"email":"alice@example.test","source":"` + strings.Repeat("я", runner.MaxSource/2+1) + `","version":0}`,
	} {
		send(alice, save, invalid, 400)
	}
	if got := decode(send(alice, save, initial, 200)); got.Version != 1 || got.Source != "" {
		t.Fatal("empty draft not saved")
	}
	send(alice, save, initial, 409)
	escaped := `{"email":"alice@example.test","source":"` + strings.Repeat(`\u003c`, runner.MaxSource) + `","version":1}`
	send(alice, save, escaped, 200)
	if got := decode(send(alice, read, account, 200)); got.Version != 2 || got.Source != strings.Repeat("<", runner.MaxSource) {
		t.Fatal("escaped draft lost")
	}
	replies := make(chan *httptest.ResponseRecorder, 2)
	for _, src := range []string{"left", "right"} {
		go func() {
			replies <- post(alice, save, fmt.Sprintf(`{"email":"alice@example.test","source":%q,"version":2}`, src), origin)
		}()
	}
	first, second := <-replies, <-replies
	if first.Code != 200 {
		first, second = second, first
	}
	if first.Code != 200 || second.Code != 409 || second.Body.Len() != 0 {
		t.Fatal("expected exactly one successful write")
	}
	winner := decode(first.Body.String())
	if winner.Version != 3 || winner != decode(send(alice, read, account, 200)) {
		t.Fatal("concurrent write lost")
	}
	if decode(send(bob, read, `{"email":"bob@example.test"}`, 200)) != (progress.Draft{}) {
		t.Fatal("draft crossed accounts")
	}
	send(alice, "print-order/open", account, 200)
	if decode(send(alice, "print-order/draft/read", account, 200)) != (progress.Draft{}) {
		t.Fatal("draft crossed lessons")
	}
	revealed := func() int {
		t.Helper()
		var n int
		must(db.QueryRow(ctx, "SELECT COUNT(*) FROM study_progress WHERE solution_revealed_at IS NOT NULL").Scan(&n))
		return n
	}
	for level := 0; level <= 5; level++ {
		body := fmt.Sprintf(`{"email":"alice@example.test","level":%d}`, level)
		if level == 0 || level == 5 {
			send(alice, help, body, 400)
			continue
		}
		var got map[string]string
		must(json.Unmarshal([]byte(send(alice, help, body, 200)), &got))
		walk := c.Modules[0].Stages[0].Lessons[0].Walkthrough
		if len(got) != 1 || got["text"] == "" {
			t.Fatal("unexpected help response")
		}
		if level < 4 {
			if got["text"] != walk.Hints[level-1] || revealed() != 0 {
				t.Fatal("incorrect hint or premature reveal")
			}
		} else if got["text"] != walk.Code || revealed() != 1 {
			t.Fatal("solution missing or not recorded")
		}
	}
	send(alice, help, reveal, 200)
	if winner != decode(send(alice, read, account, 200)) {
		t.Fatal("help overwrote draft")
	}
	user, err := service.Session(ctx, alice.Value)
	must(err)
	overview, err := store.Map(ctx, user.ID)
	must(err)
	if overview.LastLessonID != "print-order" || overview.Modules[0].Stages[0].Lessons[0].Completed {
		t.Fatal("draft or help changed progress")
	}
}
