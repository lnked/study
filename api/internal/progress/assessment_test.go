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

func TestRequirements(t *testing.T) {
	for _, n := range []int{9, 10} {
		state := assessmentState{credits: map[string]Credit{}}
		tasks := course.Challenges("intro", 1)[:n]
		tasks[n-1].Control = true
		for _, task := range tasks[:7] {
			state.credits[task.ID] = Credit{Solved: true, Independent: true}
		}
		if a := state.project("", tasks); a.Required != 8 || a.Solved != 7 || a.meetsRequirements() {
			t.Fatalf("threshold for %d", n)
		}
		state.credits[tasks[7].ID] = Credit{Solved: true}
		if state.project("", tasks).meetsRequirements() {
			t.Fatal("passed without control")
		}
		delete(state.credits, tasks[7].ID)
		state.credits[tasks[n-1].ID] = Credit{Solved: true}
		if !state.project("", tasks).meetsRequirements() {
			t.Fatalf("eight of %d rejected", n)
		}
	}
	if ProjectPassed(nil) || ProjectPassed([]bool{true, true, true, true, false}) || !ProjectPassed([]bool{true, true}) {
		t.Fatal("project must require all items")
	}
}

func TestAssessmentState(t *testing.T) {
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
	if a.Passed || a.Legacy || len(a.Tasks) != 10 {
		t.Fatal("unexpected initial assessment")
	}
	submit := func(task Task) Assessment {
		t.Helper()
		result, correct, err := s.Submit(ctx, user, "intro", Attempt{task.ID, task.Variant}, "source", testgrade.Example(t, task.ID, task.Variant, "source", task.Expected))
		must(err)
		if !correct {
			t.Fatal("correct answer rejected")
		}
		return result
	}
	for _, task := range a.Tasks {
		a, _, err = s.AssessmentHelp(ctx, user, "intro", Attempt{task.ID, 1}, 4)
		must(err)
	}
	if a.Tasks[9].Variant != 2 || a.Tasks[9].Revealed {
		t.Fatal("control did not rotate")
	}
	for _, task := range a.Tasks {
		a = submit(task)
	}
	if a.Solved != 10 || a.Independent != 0 || a.Passed || !a.ControlPassed {
		t.Fatal("reveals did not prevent passing")
	}
	for i := range 2 {
		task := a.Tasks[i]
		ref := Attempt{task.ID, 1}
		a, err = s.Retry(ctx, user, "intro", ref)
		must(err)
		if a.Solved != 10 || !a.Tasks[i].Solved || a.Tasks[i].Revealed || a.Tasks[i].Variant != 2 {
			t.Fatal("retry lost credit or reveal flag not reset")
		}
		if _, err = s.Retry(ctx, user, "intro", ref); !errors.Is(err, ErrConflict) {
			t.Fatal("stale retry accepted")
		}
		if _, _, err = s.Submit(ctx, user, "intro", ref, "source", testgrade.Example(t, task.ID, task.Variant, "source", task.Expected)); !errors.Is(err, ErrConflict) {
			t.Fatal("stale result accepted")
		}
		for level := 1; level <= 3; level++ {
			_, hint, err := s.AssessmentHelp(ctx, user, "intro", Attempt{task.ID, 2}, level)
			must(err)
			if hint == "" {
				t.Fatal("missing hint")
			}
		}
		a = submit(a.Tasks[i])
		if a.Independent != i+1 || a.Passed != (i == 1) {
			t.Fatal("incorrect independent credit")
		}
	}
	a, _, err = s.AssessmentHelp(ctx, user, "intro", Attempt{a.Tasks[0].ID, 2}, 4)
	must(err)
	if !a.Passed || a.Independent != 2 {
		t.Fatal("earned credit revoked")
	}
	if _, err = s.Open(ctx, user, "declare"); err != nil {
		t.Fatal("next stage locked")
	}
}

func TestLegacyMigration(t *testing.T) {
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
	exec := func(sql string) { t.Helper(); _, err := db.Exec(ctx, sql); must(err) }
	exec(migration + "\n" + draftMigration)
	exec(`INSERT INTO study_accounts(email) VALUES('legacy@example.test'),('new@example.test');
 INSERT INTO study_progress(account_id,lesson_id,completed)
 VALUES (1,'print-line',true),(1,'print-order',true),(2,'print-line',true)`)
	s, err := New(ctx, db, course.Catalog())
	must(err)
	a, err := s.Assessment(ctx, 1, "intro")
	must(err)
	if !a.Passed || !a.Legacy || a.Solved != 0 {
		t.Fatal("legacy credit missing or fabricated answers")
	}
	if _, err = s.Open(ctx, 1, "declare"); err != nil {
		t.Fatal(err)
	}
	if _, err = s.Assessment(ctx, 2, "intro"); !errors.Is(err, ErrLocked) {
		t.Fatal("partial progress promoted")
	}
	sql, err := os.ReadFile("migrations/004_assessments.down.sql")
	must(err)
	exec(string(sql))
	var ok bool
	must(db.QueryRow(ctx, `SELECT to_regclass('study_assessments') IS NULL AND (SELECT count(*) FROM study_progress)=4`).Scan(&ok))
	if !ok {
		t.Fatal("rollback damaged previous data")
	}
}

func TestWorkshopExpansionPreservesEarnedProgress(t *testing.T) {
	state := assessmentState{passed: true, credits: map[string]Credit{
		"repair": {Variant: 2, Solved: true, Independent: true},
		"extend": {Variant: 1, Solved: true, Independent: true},
		"final":  {Variant: 3, Solved: true},
	}}
	tasks, err := state.challenges("arrays")
	if err != nil {
		t.Fatal(err)
	}
	a := state.project("", tasks)
	if !a.Passed || a.Solved != 3 || !a.ControlPassed || a.Independent != 2 || a.Required != 7 || len(a.Tasks) != 8 || a.Tasks[7].Variant != 3 {
		t.Fatalf("progress lost: %+v", a)
	}
	if a.meetsRequirements() {
		t.Fatal("three solves newly passed expanded stage")
	}
}
