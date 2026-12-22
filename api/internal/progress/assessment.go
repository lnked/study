package progress

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/lnked/study/api/internal/course"
	"github.com/lnked/study/api/internal/grading"
)

var ErrAttempt = errors.New("invalid assessment attempt")

type Assessment struct {
	Passed        bool   `json:"passed"`
	Legacy        bool   `json:"legacy"`
	Solved        int    `json:"solved"`
	Required      int    `json:"required"`
	Independent   int    `json:"independent"`
	ControlPassed bool   `json:"controlPassed"`
	Tasks         []Task `json:"tasks"`
}

type Task struct {
	Requirement string `json:"requirement,omitempty"`
	Kind        string `json:"kind"`
	Starter     string `json:"starter"`
	Feedback    string `json:"feedback"`
	ID          string `json:"id"`
	Title       string `json:"title"`
	Prompt      string `json:"prompt"`
	Expected    string `json:"expected"`
	TestCount   int    `json:"testCount,omitempty"`
	Control     bool   `json:"control"`
	Credit
}

type Credit struct {
	Variant     int  `json:"variant"`
	Solved      bool `json:"solved"`
	Independent bool `json:"independent"`
	Revealed    bool `json:"revealed"`
}

type Attempt struct {
	TaskID  string `json:"taskId"`
	Variant int    `json:"variant"`
}

type assessmentState struct {
	passed, legacy bool
	credits        map[string]Credit
}

func (state assessmentState) project(stage string, challenges []course.Challenge) Assessment {
	a := Assessment{Passed: state.passed, Legacy: state.legacy, Required: (4*len(challenges) + 4) / 5}
	for _, c := range challenges {
		credit := state.credits[c.ID]
		if credit.Variant == 0 {
			credit.Variant = 1
		}
		a.Tasks = append(a.Tasks, Task{Requirement: course.SkillRequirement(stage, c.ID), TestCount: len(c.Cases), ID: c.ID, Title: c.Title, Prompt: c.Prompt, Expected: c.Expected, Control: c.Control, Credit: credit, Kind: c.Kind, Starter: c.Starter, Feedback: c.Feedback})
		if credit.Solved {
			a.Solved++
			if c.Control {
				a.ControlPassed = true
			} else if credit.Independent {
				a.Independent++
			}
		}
	}
	return a
}

func (a Assessment) meetsRequirements() bool {
	return a.Solved >= a.Required && a.Independent >= 2 && a.ControlPassed
}

// A project requires all checklist items. Percentage credit never substitutes
// for a missing requirement.
func ProjectPassed(checklist []bool) bool {
	if len(checklist) == 0 {
		return false
	}
	for _, done := range checklist {
		if !done {
			return false
		}
	}
	return true
}

func (a Assessment) CheckAttempt(ref Attempt) error {
	for _, task := range a.Tasks {
		if task.ID == ref.TaskID {
			if task.Variant != ref.Variant {
				return ErrConflict
			}
			return nil
		}
	}
	return ErrUnknown
}

func (s *Service) assessmentAccess(ctx context.Context, user int64, stage string) error {
	overview, err := s.Map(ctx, user)
	if err != nil {
		return err
	}
	ready, known := overview.ready[stage]
	if !known {
		return ErrUnknown
	}
	if !ready {
		return ErrLocked
	}
	return nil
}

// Regenerate variants from stored counters only, never from client input.
func (state assessmentState) challenges(stage string) ([]course.Challenge, error) {
	challenges := course.Challenges(stage, 1)
	if len(challenges) == 0 {
		return nil, ErrLocked
	}
	for i, base := range challenges {
		if variant := state.credits[base.ID].Variant; variant > 1 {
			next := course.Challenges(stage, variant)
			if len(next) != len(challenges) || next[i].ID != base.ID {
				return nil, errors.New("inconsistent challenge variants")
			}
			challenges[i] = next[i]
		}
	}
	return challenges, nil
}

const readAssessment = `SELECT tasks,passed,legacy FROM study_assessments WHERE account_id=$1 AND stage_id=$2`

func (s *Service) Assessment(ctx context.Context, user int64, stage string) (Assessment, error) {
	if err := s.assessmentAccess(ctx, user, stage); err != nil {
		return Assessment{}, err
	}
	var state assessmentState
	err := s.db.QueryRow(ctx, readAssessment, user, stage).Scan(&state.credits, &state.passed, &state.legacy)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return Assessment{}, err
	}
	challenges, err := state.challenges(stage)
	if err != nil {
		return Assessment{}, err
	}
	return state.project(stage, challenges), nil
}

type change func(pgx.Tx, course.Challenge, *Credit) error

func (s *Service) updateAssessment(ctx context.Context, user int64, stage string, ref Attempt, apply change) (Assessment, error) {
	if err := s.assessmentAccess(ctx, user, stage); err != nil {
		return Assessment{}, err
	}
	var result Assessment
	err := pgx.BeginFunc(ctx, s.db, func(tx pgx.Tx) error {
		_, err := tx.Exec(ctx, `INSERT INTO study_assessments(account_id,stage_id) VALUES($1,$2) ON CONFLICT DO NOTHING`, user, stage)
		if err != nil {
			return err
		}
		var state assessmentState
		if err := tx.QueryRow(ctx, readAssessment+" FOR UPDATE", user, stage).Scan(&state.credits, &state.passed, &state.legacy); err != nil {
			return err
		}
		challenges, err := state.challenges(stage)
		if err != nil {
			return err
		}
		current := state.project(stage, challenges)
		if err := current.CheckAttempt(ref); err != nil {
			return err
		}
		for _, task := range challenges {
			if task.ID != ref.TaskID {
				continue
			}
			credit := state.credits[ref.TaskID]
			credit.Variant = ref.Variant
			if err := apply(tx, task, &credit); err != nil {
				return err
			}
			state.credits[ref.TaskID] = credit
			break
		}
		challenges, err = state.challenges(stage)
		if err != nil {
			return err
		}
		result = state.project(stage, challenges)
		result.Passed = result.Passed || result.meetsRequirements()
		_, err = tx.Exec(ctx, `UPDATE study_assessments SET tasks=$3,passed=$4 WHERE account_id=$1 AND stage_id=$2`, user, stage, state.credits, result.Passed)
		if err == nil && result.Passed && !state.passed {
			return earn(ctx, tx, user, stage)
		}
		return err
	})
	return result, err
}

func (s *Service) Submit(ctx context.Context, user int64, stage string, ref Attempt, source string, result grading.Result) (Assessment, bool, error) {
	correct := false
	a, err := s.updateAssessment(ctx, user, stage, ref, func(tx pgx.Tx, task course.Challenge, c *Credit) error {
		correct = result.Correct(stage, task.ID, ref.Variant, source)
		if correct {
			c.Solved = true
			if !task.Control && !c.Revealed {
				c.Independent = true
			}
		}
		return saveAttempt(ctx, tx, user, Submission{StageID: stage, TaskID: task.ID, Variant: ref.Variant, Version: s.catalog.Version, Source: source, Status: result.Public.Status, Correct: correct})
	})
	return a, correct, err
}

func (s *Service) AssessmentHelp(ctx context.Context, user int64, stage string, ref Attempt, level int) (Assessment, string, error) {
	if level < 1 || level > 4 {
		return Assessment{}, "", ErrLevel
	}
	var text string
	a, err := s.updateAssessment(ctx, user, stage, ref, func(_ pgx.Tx, task course.Challenge, c *Credit) error {
		if level < 4 {
			text = task.Hints[level-1]
			return nil
		}
		text = task.Solution
		if task.Control && !c.Solved {
			c.Variant++
		} else {
			c.Revealed = true
		}
		return nil
	})
	if err != nil {
		return Assessment{}, "", err
	}
	return a, text, nil
}

func (s *Service) Retry(ctx context.Context, user int64, stage string, ref Attempt) (Assessment, error) {
	return s.updateAssessment(ctx, user, stage, ref, func(_ pgx.Tx, task course.Challenge, c *Credit) error {
		if task.Control || !c.Revealed {
			return ErrAttempt
		}
		c.Variant++
		c.Revealed = false
		return nil
	})
}

// Localize changes only the fresh public projection, after access and grading.
func (a Assessment) Localize(locale string) {
	for i := range a.Tasks {
		t := &a.Tasks[i]
		t.Kind = course.AssessmentText(locale, t.Kind)
		t.Title = course.AssessmentText(locale, t.Title)
		t.Feedback = course.AssessmentText(locale, t.Feedback)
		t.Requirement = course.AssessmentText(locale, t.Requirement)
		t.Prompt = course.AssessmentPrompt(locale, t.Prompt)
	}
}
