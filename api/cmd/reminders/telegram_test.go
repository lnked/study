package main

import (
	"crypto/rand"
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/lnked/study/api/internal/auth"
	"github.com/lnked/study/api/internal/course"
	"github.com/lnked/study/api/internal/progress"
	"github.com/lnked/study/api/internal/reminders"
	"github.com/lnked/study/api/internal/testdb"
)

type fakeTransport func(*http.Request) (*http.Response, error)

func (f fakeTransport) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestBot(t *testing.T) {
	if configuredBot("", "") != nil {
		t.Fatal("enabled by default")
	}
	ctx := t.Context()
	db := testdb.New(t)
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	_, err := auth.New(ctx, db, rand.Text()+rand.Text(), nil)
	must(err)
	store, err := progress.New(ctx, db, course.Catalog())
	must(err)
	_, err = db.Exec(ctx, "INSERT INTO study_accounts(email) VALUES('sample@example.test')")
	must(err)
	if _, err = store.Telegram(ctx, 1, 123, "", "telegram-link"); !errors.Is(err, progress.ErrLocked) {
		t.Fatal(err)
	}
	must(store.SetSettings(ctx, 1, progress.Settings{Theme: "light", Time: "12:00", Timezone: "UTC", Weekdays: []int{1}}))
	link, err := store.Telegram(ctx, 1, 123, "study_bot", "telegram-link")
	must(err)
	now := time.Date(2026, 1, 5, 12, 0, 0, 0, time.UTC)
	b := configuredBot("study_bot", "testing")
	updates := "[]"
	sends := 0
	b.id = 123
	b.client.Transport = fakeTransport(func(r *http.Request) (*http.Response, error) {
		var result string
		switch r.URL.Path {
		case "/bottesting/getMe":
			result = `{"id":123,"username":"study_bot"}`
		case "/bottesting/getUpdates":
			result = updates
			updates = "[]"
		case "/bottesting/sendMessage":
			data, _ := io.ReadAll(r.Body)
			if !strings.Contains(string(data), `"chat_id":"55"`) {
				t.Fatal("wrong recipient")
			}
			sends++
			if sends == 1 {
				return nil, errors.New("transport error")
			}
			result = `{"message_id":42}`
		default:
			t.Fatal("unexpected method")
		}
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(`{"ok":true,"result":` + result + `}`))}, nil
	})
	tick := func() { t.Helper(); _, e := b.tick(ctx, db, now, "lesson"); must(e) }
	start := `[{"update_id":7,"message":{"chat":{"type":"private","id":55},"text":"/start ` + link.Code + `"}}]`
	updates = strings.Replace(start, "private", "group", 1)
	tick()
	if sends != 0 {
		t.Fatal("group accepted")
	}
	updates = start
	tick()
	tick()
	if sends != 1 || b.offset != 8 {
		t.Fatal("delivery retried or missed")
	}
	status, err := store.Telegram(ctx, 1, 123, b.name, "telegram")
	must(err)
	if !status.Linked || status.Code != "" {
		t.Fatal("pairing")
	}
	now = now.AddDate(0, 0, 7)
	other, err := store.Telegram(ctx, 1, 456, "other_bot", "telegram")
	must(err)
	if other.Linked {
		t.Fatal("consent transferred")
	}
	must(reminders.Command(ctx, db, 456, 55, "/stop"))
	status, err = store.Telegram(ctx, 1, 123, b.name, "telegram")
	must(err)
	if !status.Linked {
		t.Fatal("wrong bot revoked link")
	}
	n, err := reminders.TelegramTick(ctx, db, 456, now, nil)
	must(err)
	if n != 0 {
		t.Fatal("wrong bot delivered")
	}
	updates = `[{"update_id":8,"message":{"chat":{"type":"private","id":55},"text":"/stop"}}]`
	tick()
	updates = start
	tick()
	if sends != 1 {
		t.Fatal("replayed link or ignored opt-out")
	}
	link, err = store.Telegram(ctx, 1, 123, b.name, "telegram-link")
	must(err)
	_, err = store.Telegram(ctx, 1, 123, b.name, "telegram-unlink")
	must(err)
	updates = `[{"update_id":9,"message":{"chat":{"type":"private","id":55},"text":"/start ` + link.Code + `"}}]`
	tick()
	if sends != 1 {
		t.Fatal("cancelled pairing accepted")
	}

	link, err = store.Telegram(ctx, 1, 123, b.name, "telegram-link")
	must(err)
	_, err = db.Exec(ctx, "UPDATE study_telegram SET expires_at=now()-interval '1 minute'")
	must(err)
	must(reminders.Command(ctx, db, 123, 55, "/start "+link.Code))
	tick()
	if sends != 1 {
		t.Fatal("expired code accepted")
	}
	link, err = store.Telegram(ctx, 1, 123, b.name, "telegram-link")
	must(err)
	must(reminders.Command(ctx, db, 123, 55, "/start "+link.Code))
	delivered, err := b.tick(ctx, db, now, "lesson")
	must(err)
	tick()
	if delivered != 1 || sends != 2 {
		t.Fatal("expected one successful delivery after re-linking")
	}
}
