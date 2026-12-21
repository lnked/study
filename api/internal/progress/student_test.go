package progress

import (
	"crypto/rand"
	"errors"
	"os"
	"testing"

	"github.com/lnked/study/api/internal/auth"
	"github.com/lnked/study/api/internal/course"
	"github.com/lnked/study/api/internal/testdb"
	"github.com/lnked/study/api/internal/testgrade"
)

func TestSettingsValidation(t *testing.T) {
	good := Settings{Theme: "system", Timezone: "UTC", Weekdays: []int{}, Time: "09:30"}
	if !good.valid() {
		t.Fatal("valid default rejected")
	}
	for _, bad := range []Settings{
		{Theme: "blue", Timezone: "UTC", Weekdays: []int{}, Time: "09:30"},
		{Theme: "light", Timezone: "Local", Weekdays: []int{}, Time: "09:30"},
		{Theme: "system", Timezone: "UTC", Weekdays: []int{1, 1}, Time: "09:30"},
		{Theme: "system", Timezone: "UTC", Weekdays: []int{0}, Time: "09:30"},
		{Theme: "system", Timezone: "UTC", Weekdays: []int{7}, Time: "24:59"},
		{Theme: "system", Timezone: "UTC", Weekdays: []int{}, Time: "09:30", EmailEnabled: true},
	} {
		if bad.valid() {
			t.Fatal("invalid setting accepted")
		}
	}
}

func TestStudentProgress(t *testing.T) {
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
	c := course.Catalog()
	s, err := New(ctx, db, c)
	must(err)
	exec := func(sql string) { t.Helper(); _, err := db.Exec(ctx, sql); must(err) }
	exec("INSERT INTO study_accounts(email) VALUES('a@example.test')")
	for _, id := range []string{"print-line", "print-order"} {
		_, err := s.Open(ctx, 1, id)
		must(err)
		must(s.Complete(ctx, 1, id))
	}
	for range 2 {
		for _, task := range course.Challenges("intro", 1) {
			_, _, err = s.Submit(ctx, 1, "intro", Attempt{task.ID, 1}, "my code", testgrade.Example(t, task.ID, 1, "my code", task.Expected))
			must(err)
		}
	}
	read := func() Student { t.Helper(); out, err := s.Student(ctx, 1); must(err); return out }
	out := read()
	if len(out.Skills) != 1 || len(out.Reviews) != 1 || out.Reviews[0].Due || out.Reviews[0].Interval != 1 {
		t.Fatal("invalid first review or duplicate skill")
	}
	if !errors.Is(s.Review(ctx, 1, "intro", 1), ErrConflict) {
		t.Fatal("early review accepted")
	}
	exec("UPDATE study_skills SET earned_at=now()-interval '16 days'")
	for _, n := range []int{1, 3, 7, 14} {
		r := read().Reviews
		if len(r) != 1 || !r[0].Due || r[0].Interval != n {
			t.Fatal("bad spaced schedule")
		}
		must(s.Review(ctx, 1, "intro", n))
		if !errors.Is(s.Review(ctx, 1, "intro", n), ErrConflict) {
			t.Fatal("review replay advanced schedule")
		}
	}
	if len(read().Reviews) != 0 {
		t.Fatal("review queue never empties")
	}
	if _, err = s.Open(ctx, 1, "declare"); err != nil {
		t.Fatal(err)
	}
	exec("UPDATE study_attempts SET created_at='2025-01-02T00:15:00Z'")
	p := Settings{Theme: "dark", Timezone: "America/New_York", Weekdays: []int{1}, Time: "10:22", EmailEnabled: true}
	must(s.SetSettings(ctx, 1, p))
	activity := read().Activity
	if activity[len(activity)-1] != (Activity{"2025-01-01", 20}) {
		t.Fatal("local date incorrect")
	}
	p.Revision = read().Settings.Revision
	p.Timezone = "UTC"
	must(s.SetSettings(ctx, 1, p))
	activity = read().Activity
	if activity[len(activity)-1] != (Activity{"2025-01-02", 20}) {
		t.Fatal("timezone update lost activity")
	}
	for range 11 {
		must(s.RecordCheck(ctx, 1, "print-line", "lesson", "ok", true))
	}
	c.Version = "next-version"
	s, err = New(ctx, db, c)
	must(err)
	page, err := s.History(ctx, 1, 0)
	must(err)
	if len(page.Attempts) != 30 || !page.More {
		t.Fatal("wrong first page")
	}
	tail, err := s.History(ctx, 1, page.Attempts[29].ID)
	must(err)
	if len(tail.Attempts) != 1 || tail.More || tail.Attempts[0].Version == c.Version || tail.Attempts[0].Variant != 1 || tail.Attempts[0].Source != "my code" || !tail.Attempts[0].Correct {
		t.Fatal("lost original version or result")
	}
	down, err := os.ReadFile("migrations/006_student.down.sql")
	must(err)
	exec(string(down))
	s, err = New(ctx, db, c)
	must(err)
	out = read()
	if out.Settings.EmailEnabled || len(out.Skills) != 1 || len(out.Reviews) != 0 {
		t.Fatal("rollback lost data or retained sends")
	}
}
