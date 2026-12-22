// Package testgrade supplies deterministic sandbox responses for persistence tests.
package testgrade

import (
	"context"
	"strings"
	"testing"

	"github.com/lnked/study/api/internal/course"
	"github.com/lnked/study/api/internal/grading"
	"github.com/lnked/study/api/internal/runner"
)

func Reference(t testing.TB, stage string, task course.Challenge) grading.Result {
	t.Helper()
	run := func(_ context.Context, source string) (runner.Result, error) {
		output := task.Expected
		if source != task.Solution {
			var b strings.Builder
			for _, c := range task.Cases {
				b.WriteString(c.Expected)
			}
			b.WriteString(course.Probe(stage, task.ID, 1, task.Cases).Expected)
			output = b.String()
		}
		return runner.Result{Status: "ok", Output: output}, nil
	}
	r, err := grading.Evaluate(t.Context(), run, stage, task.ID, 1, task.Solution)
	if err != nil || !r.Correct(stage, task.ID, 1, task.Solution) {
		t.Fatalf("%s/%s reference rejected: %v %+v", stage, task.ID, err, r.Checks)
	}
	return r
}

func Example(t testing.TB, id string, v int, source, output string) grading.Result {
	t.Helper()
	r, err := grading.Evaluate(t.Context(), func(context.Context, string) (runner.Result, error) {
		return runner.Result{Status: "ok", Output: output}, nil
	}, "intro", id, v, source)
	if err != nil {
		t.Fatal(err)
	}
	return r
}
