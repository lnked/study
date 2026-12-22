package grading

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strings"
	"testing"

	"github.com/lnked/study/api/internal/course"
	"github.com/lnked/study/api/internal/runner"
)

const source = `package main
import "fmt"
func Solve(n int) int { return n*2 }
func main(){fmt.Println(Solve(3))}
`

func TestPrivateCases(t *testing.T) {
	q := course.Challenge{ID: "double", Expected: "6\n", Cases: []course.Case{{Input: 3, Expected: "6\n"}, {Input: 0, Expected: "0\n"}, {Input: 1367, Expected: "2734\n"}}}
	for _, tc := range []struct {
		name, public, status, private string
		calls                         int
		pass                          bool
	}{
		{"valid", "6\n", "ok", "6\n0\n2734\n", 2, true},
		{"wrong example", "5\n", "ok", "", 1, false},
		{"constant", "6\n", "ok", "6\n6\n6\n", 2, false},
		{"main fakes example", "6\n", "ok", "7\n0\n2734\n", 2, false},
		{"extra lines", "6\n", "ok", "6\n0\n2734\nextra", 2, false},
		{"panic", "6\n", "runtime_error", "panic 1367", 2, false},
		{"compile", "6\n", "compile_error", "bad input 1367", 2, false},
		{"timeout", "6\n", "timeout", "1367", 2, false},
		{"output", "6\n", "output_limit", "1367", 2, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			calls := 0
			run := func(_ context.Context, s string) (runner.Result, error) {
				calls++
				if calls == 1 {
					if s != source {
						t.Fatal("original changed")
					}
					return runner.Result{Status: "ok", Output: tc.public}, nil
				}
				if strings.Contains(s, "2734") || !strings.Contains(s, "Solve(1367)") {
					t.Fatal("wrong harness")
				}
				return runner.Result{Status: tc.status, Output: tc.private}, nil
			}
			r, err := check(t.Context(), run, "types", 1, q, source)
			if err != nil || calls != tc.calls || r.Correct("types", q.ID, 1, source) != tc.pass || r.Public.Output != tc.public || r.Checks.Total != 3 {
				t.Fatalf("bad grade %+v %v", r, err)
			}
			if r.Correct("types", q.ID, 2, source) || r.Correct("types", q.ID, 1, "different") || r.Correct("loops", q.ID, 1, source) {
				t.Fatal("replayed grade")
			}
			data, _ := json.Marshal(r.Checks)
			if strings.Contains(string(data), "1367") || strings.Contains(string(data), "2734") {
				t.Fatal("private data exposed")
			}
		})
	}
}
func TestStructure(t *testing.T) {
	for _, tc := range []struct {
		stage, body string
		valid       bool
	}{
		{"loops", "// for\nreturn 6", false},
		{"loops", "_ = func(){for{}};return 6", false},
		{"loops", "for n>0 {n--};return n", true},
		{"loops", "for range n {};return 0", true},
		{"conditions", `return "if"`, false},
		{"conditions", `switch n {case 1:return "yes"};return "no"`, true},
	} {
		s := strings.Replace(source, "return n*2", tc.body, 1)
		if tc.stage == "conditions" {
			s = strings.Replace(s, "int) int", "int) string", 1)
		}
		_, hint := program(tc.stage, "", s, nil)
		if (hint == "") != tc.valid {
			t.Errorf("%s: %q", tc.body, hint)
		}
	}
	for _, s := range []string{"invalid", strings.Replace(source, "Solve(", "other(", 1), strings.Replace(source, "n int", "a,b int", 1), strings.Replace(source, "int) int", "int) float64", 1)} {
		if _, hint := program("types", "", s, nil); hint == "" {
			t.Error("accepted invalid signature")
		}
	}
}
func TestCancelledOrUnavailable(t *testing.T) {
	q := course.Challenge{Expected: "6\n", Cases: []course.Case{{Input: 3, Expected: "6\n"}, {Input: 0, Expected: "0\n"}}}
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	i := 0
	_, err := check(ctx, func(context.Context, string) (runner.Result, error) {
		i++
		cancel()
		return runner.Result{Status: "ok", Output: q.Expected}, nil
	}, "types", 1, q, source)
	if !errors.Is(err, context.Canceled) || i != 1 {
		t.Fatal("continued after cancel")
	}
	offline := errors.New("offline")
	_, err = check(t.Context(), func(_ context.Context, s string) (runner.Result, error) {
		if s == source {
			return runner.Result{Status: "ok", Output: q.Expected}, nil
		}
		return runner.Result{}, offline
	}, "types", 1, q, source)
	if !errors.Is(err, offline) {
		t.Fatal("infrastructure failure scored")
	}
}

func TestGradingDocker(t *testing.T) {
	if os.Getenv("STUDY_TEST_RUNNER") != "true" {
		t.Skip("requires local runner")
	}
	docker, err := runner.NewDocker(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	defer docker.Close()
	run := func(ctx context.Context, s string) (runner.Result, error) {
		return docker.Run(ctx, runner.Job{Source: s})
	}
	for _, stage := range []string{"types", "loops", "conditions", "arrays", "contacts", "expenses", "backend"} {
		tasks := course.Challenges(stage, 1)
		q := tasks[len(tasks)-1]
		t.Run(stage, func(t *testing.T) {
			r, err := Evaluate(t.Context(), run, stage, q.ID, 1, q.Solution)
			if err != nil || !r.Correct(stage, q.ID, 1, q.Solution) {
				t.Fatalf("reference failed %v %v %+v", err, r.Public, r.Checks)
			}
		})
	}
	q := course.Challenges("types", 1)[0]
	fake := strings.Replace(source, "n*2", strings.TrimSpace(q.Expected), 1)
	r, err := Evaluate(t.Context(), run, "types", q.ID, 1, fake)
	if err != nil || r.Public.Output != q.Expected || r.passed || r.Checks == nil || len(r.Checks.Passed) < 2 {
		t.Fatalf("constant grade %v %+v", err, r)
	}
	fmt.Println("constant passed example but failed hidden cases")
}

func TestAllReferenceProgramsMeetStructureRules(t *testing.T) {
	for _, module := range course.Catalog().Modules {
		for _, stage := range module.Stages {
			if stage.ID == "intro" {
				continue
			}
			for _, v := range []int{1, 2} {
				for _, q := range course.Challenges(stage.ID, v) {
					if _, hint := privateProgram(stage.ID, q.ID, q.Solution, q.Cases, v, course.Probe(stage.ID, q.ID, v, q.Cases)); hint != "" {
						t.Errorf("%s/%s: %s", stage.ID, q.ID, hint)
					}
				}
			}
		}
	}
	for _, pair := range [][2]string{{"channels", "final"}, {"goroutines", "final"}, {"arrays", "total"}, {"maps", "new-key"}, {"slices", "sum"}} {
		if _, hint := program(pair[0], pair[1], source, nil); hint == "" {
			t.Errorf("accepted arithmetic shortcut %v", pair)
		}
	}
}
