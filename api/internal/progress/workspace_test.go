package progress

import (
	"crypto/rand"
	"errors"

	"testing"

	"github.com/lnked/study/api/internal/auth"
	"github.com/lnked/study/api/internal/course"
	"github.com/lnked/study/api/internal/testdb"
)

func TestWorkspace(t *testing.T) {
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
	var user int64
	must(db.QueryRow(ctx, `INSERT INTO study_accounts(email) VALUES('one@example.test') RETURNING id`).Scan(&user))
	for _, id := range []string{"print-line", "print-order"} {
		_, err = s.Open(ctx, user, id)
		must(err)
		must(s.Complete(ctx, user, id))
	}
	// A restart after completing lessons must not re-run the legacy backfill.
	s, err = New(ctx, db, c)
	must(err)
	a, err := s.Assessment(ctx, user, "intro")
	must(err)
	k := WorkKey{Stage: "intro", Task: a.Tasks[0].ID, Variant: a.Tasks[0].Variant}
	d, err := s.StoreWorkspace(ctx, user, k, Document{Logic: "hello"}, false)
	must(err)
	if d.Revision != 1 {
		t.Fatal(d)
	}
	if _, err = s.StoreWorkspace(ctx, user, k, Document{Logic: "overwrite"}, false); !errors.Is(err, ErrConflict) {
		t.Fatal(err)
	}
	if _, err = s.StoreWorkspace(ctx, user, k, d, true); !errors.Is(err, ErrAttempt) {
		t.Fatal(err)
	}
	d.Logic = "changed"
	_, err = s.StoreWorkspace(ctx, user, k, d, false)
	must(err)
	if _, err = s.StoreWorkspace(ctx, user, k, d, false); !errors.Is(err, ErrConflict) {
		t.Fatal(err)
	}
	got, err := s.Workspace(ctx, user, k)
	must(err)
	if got.Logic != "changed" || got.Revision != 2 || got.Passed {
		t.Fatal(got)
	}
	var other int64
	must(db.QueryRow(ctx, `INSERT INTO study_accounts(email) VALUES('two@example.test') RETURNING id`).Scan(&other))
	if otherDoc, _ := s.Workspace(ctx, other, k); otherDoc.Logic != "" {
		t.Fatal("document leaked")
	}

	for _, m := range c.Modules {
		for _, stage := range m.Stages {
			if stage.ID == "calculator" {
				_, err = db.Exec(ctx, "INSERT INTO study_calculator(account_id,source,passed) VALUES($1,'',true)", user)
			} else {
				_, err = db.Exec(ctx, "INSERT INTO study_assessments(account_id,stage_id,passed) VALUES($1,$2,true)", user, stage.ID)
			}
			must(err)
			for _, lesson := range stage.Lessons {
				_, err = db.Exec(ctx, "INSERT INTO study_progress(account_id,lesson_id,completed) VALUES($1,$2,true) ON CONFLICT DO NOTHING", user, lesson.ID)
				must(err)
			}
		}
	}
	if !errors.Is(s.Graduate(ctx, user), ErrLocked) {
		t.Fatal("missing projects")
	}
	for _, id := range []string{"contacts", "expenses", "downloader", "rest", "backend"} {
		_, err = s.StoreWorkspace(ctx, user, WorkKey{Stage: id}, Document{Logic: "tested"}, true)
		must(err)
	}
	draft, err := s.StoreWorkspace(ctx, user, WorkKey{Stage: "contacts"}, Document{Revision: 1, Logic: "new draft"}, false)
	must(err)
	if !draft.Passed {
		t.Fatal("draft lost earned credit")
	}
	must(s.Graduate(ctx, user))
	info, err := s.Insights(ctx, user)
	must(err)
	if info.Graduated == nil || len(info.Projects) != 5 {
		t.Fatal(info)
	}
	must(s.SetGoal(ctx, user, 20))
	must(s.Graduate(ctx, user))
	again, err := s.Insights(ctx, user)
	must(err)
	if !again.Graduated.Equal(*info.Graduated) || again.Target != 20 {
		t.Fatal(again)
	}
}
