package progress

import (
	"crypto/rand"
	"testing"

	"github.com/lnked/study/api/internal/auth"
	"github.com/lnked/study/api/internal/course"
	"github.com/lnked/study/api/internal/grading"
	"github.com/lnked/study/api/internal/runner"
	"github.com/lnked/study/api/internal/testdb"
	"github.com/lnked/study/api/internal/testgrade"
)

func TestResumeAfterCalculatorThroughGraduation(t *testing.T) {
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
	old := c
	old.Modules = c.Modules[:1]
	_, err = New(ctx, db, old)
	must(err)
	var user int64
	must(db.QueryRow(ctx, `INSERT INTO study_accounts(email) VALUES('resume@example.test') RETURNING id`).Scan(&user))
	for _, stage := range old.Modules[0].Stages {
		if stage.ID == "calculator" {
			continue
		}
		for _, lesson := range stage.Lessons {
			_, err = db.Exec(ctx, `INSERT INTO study_progress(account_id,lesson_id,completed) VALUES($1,$2,true)`, user, lesson.ID)
			must(err)
		}
		_, err = db.Exec(ctx, `INSERT INTO study_assessments(account_id,stage_id,passed) VALUES($1,$2,true)`, user, stage.ID)
		must(err)
	}
	_, err = db.Exec(ctx, `INSERT INTO study_calculator(account_id,source,passed) VALUES($1,'{}',true)`, user)
	must(err)
	s, err := New(ctx, db, c)
	must(err)
	for _, m := range c.Modules[1:] {
		for _, stage := range m.Stages {
			for _, lesson := range stage.Lessons {
				_, err = s.Open(ctx, user, lesson.ID)
				must(err)
				must(s.Complete(ctx, user, lesson.ID))
			}
			a, err := s.Assessment(ctx, user, stage.ID)
			must(err)
			for _, task := range course.Challenges(stage.ID, 1) {
				ref := Attempt{task.ID, 1}
				if task.Control {
					_, correct, err := s.Submit(ctx, user, stage.ID, ref, "incorrect", grading.Result{Public: runner.Result{Status: "ok", Output: task.Expected}})
					must(err)
					if correct {
						t.Fatal(stage.ID)
					}
				}
				a, _, err = s.Submit(ctx, user, stage.ID, ref, task.Solution, testgrade.Reference(t, stage.ID, task))
				must(err)
			}
			if !a.Passed {
				t.Fatal(stage.ID)
			}
		}
	}
	view, err := s.Map(ctx, user)
	must(err)
	for _, m := range view.Modules {
		for _, stage := range m.Stages {
			if stage.Status != "completed" {
				t.Fatal(stage.ID)
			}
		}
	}
}
