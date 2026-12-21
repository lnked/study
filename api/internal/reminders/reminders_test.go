package reminders

import (
	"context"
	"crypto/rand"
	"errors"
	"sync/atomic"
	"testing"
	"time"

	"github.com/lnked/study/api/internal/auth"
	"github.com/lnked/study/api/internal/course"
	"github.com/lnked/study/api/internal/progress"
	"github.com/lnked/study/api/internal/testdb"
)

func TestReminderDelivery(t *testing.T) {
	db := testdb.New(t)
	ctx := t.Context()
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
	_, err = db.Exec(ctx, "INSERT INTO study_accounts(email) VALUES('user@example.test')")
	must(err)
	now := time.Date(2026, 1, 4, 22, 10, 0, 0, time.UTC) // Monday in Moscow.
	p := progress.Settings{Theme: "system", Timezone: "Europe/Moscow", Time: "01:10", Weekdays: []int{1}}
	var calls atomic.Int32
	send := func(_ context.Context, to string) error {
		if to != "user@example.test" {
			t.Error("wrong recipient")
		}
		calls.Add(1)
		return nil
	}
	tick := func(want int) {
		t.Helper()
		n, err := Tick(ctx, db, now, send)
		must(err)
		if n != want {
			t.Fatal("unexpected deliveries")
		}
	}
	save := func() { t.Helper(); must(store.SetSettings(ctx, 1, p)); p.Revision++ }
	tick(0)
	save()
	tick(0)
	p.EmailEnabled = true
	save()
	jobs, err := due(ctx, db, now)
	must(err)
	if len(jobs) != 1 {
		t.Fatal("local weekday ignored")
	}
	p.Time = "01:11"
	save()
	ok, err := deliver(ctx, db, jobs[0], send)
	must(err)
	if ok {
		t.Fatal("stale schedule delivered")
	}
	now = now.Add(time.Minute)
	jobs, err = due(ctx, db, now)
	must(err)
	p.EmailEnabled = false
	save()
	ok, err = deliver(ctx, db, jobs[0], send)
	must(err)
	if ok {
		t.Fatal("unsubscribed job delivered")
	}
	p.EmailEnabled = true
	save()
	errs := make(chan error, 2)
	for range 2 {
		go func() { _, err := Tick(ctx, db, now, send); errs <- err }()
	}
	must(<-errs)
	must(<-errs)
	tick(0)
	if calls.Load() != 1 {
		t.Fatal("duplicate reminder")
	}
	now = now.AddDate(0, 0, 7)
	n, err := Tick(ctx, db, now, func(context.Context, string) error { return errors.New("channel unavailable") })
	must(err)
	if n != 0 {
		t.Fatal("unavailable channel counted as delivered")
	}
	tick(0)
	now = now.AddDate(0, 0, 7)
	tick(1)
}
