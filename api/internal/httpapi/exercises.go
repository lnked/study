package httpapi

import (
	"context"
	"errors"
	"github.com/lnked/study/api/internal/progress"
	"github.com/lnked/study/api/internal/runner"
	"strings"
)

type resultSummary struct {
	Passed int    `json:"passed"`
	Total  int    `json:"total"`
	Status string `json:"status"`
}

func (l Login) gradeExercise(ctx context.Context, source string, x progress.Exercise) (resultSummary, error) {
	out := resultSummary{Status: "ok", Total: len(x.Cases)}
	if !l.runnerEnabled() || l.RunJob == nil {
		return out, errors.New("runner unavailable")
	}
	if len(source) > runner.MaxSource || strings.TrimSpace(source) == "" || len(x.Cases) == 0 {
		return out, progress.ErrAttempt
	}
	for _, test := range x.Cases {
		got, err := l.RunJob(ctx, runner.Job{Source: source, Input: test.Input})
		if err != nil {
			return out, err
		}
		// Student stdout and diagnostics can echo a hidden input. Never return them here.
		if got.Status != "ok" {
			out.Status = got.Status
			break
		}
		if strings.TrimSuffix(got.Output, "\n") != strings.TrimSuffix(test.Expected, "\n") {
			out.Status = "wrong"
			break
		}
		out.Passed++
	}
	return out, nil
}
func (l Login) publish(ctx context.Context, in workRequest, token string, account int64) (any, error) {
	if ed := in.Edition; ed != nil && ed.Published && len(ed.Material.Exercises) > 0 {
		if e := ed.Material.ValidateExercises(true); e != nil {
			return nil, e
		}
		for _, x := range ed.Material.Exercises {
			result, e := l.gradeExercise(ctx, x.Reference, x)
			if e != nil {
				return nil, e
			}
			if result.Status != "ok" {
				return nil, progress.ErrAttempt
			}
		}
		current, e := l.Service.Session(ctx, token)
		if e != nil || current.ID != account || current.Email != l.AdminEmail {
			return nil, progress.ErrLocked
		}
	}
	return l.Progress.Studio(ctx, in.Lesson, in.Locale, in.Edition)
}
