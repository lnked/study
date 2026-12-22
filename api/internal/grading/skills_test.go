package grading

import (
	"context"
	"fmt"
	"go/parser"
	"go/token"
	"os"
	"strings"
	"testing"

	"github.com/lnked/study/api/internal/course"
	"github.com/lnked/study/api/internal/runner"
)

func TestWorkshopArithmetic(t *testing.T) {
	for _, m := range course.Catalog().Modules[1:] {
		for _, s := range m.Stages {
			for _, q := range course.Challenges(s.ID, 1) {
				shortcut := strings.NewReplacer("return -n", "return 2*n+3", "return 0\n}", "return 2*n+3\n}").Replace(q.Starter)
				if _, hint := program(s.ID, q.ID, shortcut, q.Cases); hint == "" {
					t.Errorf("%s/%s accepted arithmetic after setup", s.ID, q.ID)
				}
				if _, hint := program(s.ID, q.ID, source, q.Cases); hint == "" {
					t.Errorf("%s/%s accepted bare arithmetic", s.ID, q.ID)
				}
			}
		}
	}
}

// Batch private calls with the same header so all probes run in the actual
// sandbox without a container per task. Never execute submitted code here.
func TestSkillsDocker(t *testing.T) {
	if os.Getenv("STUDY_TEST_RUNNER") != "true" {
		t.Skip("requires Docker")
	}
	d, err := runner.NewDocker(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	defer d.Close()
	for _, m := range course.Catalog().Modules[1:] {
		for _, s := range m.Stages {
			t.Run(s.ID, func(t *testing.T) {
				var code, want strings.Builder
				for _, v := range []int{1, 2, 49} {
					for _, q := range course.Challenges(s.ID, v) {
						probe := course.Probe(s.ID, q.ID, v, q.Cases)
						if probe.Expected == "" {
							continue
						}
						h, hint := privateProgram(s.ID, q.ID, q.Solution, q.Cases, v, probe)
						if hint != "" {
							t.Fatal(hint)
						}
						if code.Len() == 0 {
							head, _, _ := strings.Cut(h, "func Solve(")
							code.WriteString(head + "func main(){\n")
						}
						_, body, ok := strings.Cut(h, "fmt.Println((func")
						if !ok {
							t.Fatal(q.ID)
						}
						body, _, ok = strings.Cut(body, ")(2))\n}")
						if !ok {
							t.Fatal(q.ID)
						}
						fmt.Fprintf(&code, "fmt.Println(%q, (func%s)(2))\n", fmt.Sprint(v, q.ID), body)
						fmt.Fprintf(&want, "%s %s", fmt.Sprint(v, q.ID), probe.Expected)
					}
				}
				if code.Len() == 0 {
					return
				}
				source := code.String() + "}"
				if _, err := parser.ParseFile(token.NewFileSet(), "main.go", source, parser.SkipObjectResolution); err != nil {
					t.Fatal(err)
				}
				got, err := d.Run(t.Context(), runner.Job{Source: source})
				if err != nil || got.Status != "ok" || got.Output != want.String() {
					t.Fatalf("%v %s %q want %q", err, got.Status, got.Output, want.String())
				}
			})
		}
	}
}

func TestFalseCreditDocker(t *testing.T) {
	if os.Getenv("STUDY_TEST_RUNNER") != "true" {
		t.Skip("requires Docker")
	}
	d, err := runner.NewDocker(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	defer d.Close()
	for _, tc := range []struct{ stage, id, body string }{
		{"context", "select", "_ = remaining;return n*2-2"},
		{"context", "select", "select{case <-ctx.Done():return remaining*2;default:return 1}"},
		{"sql", "final", "_ = sum;return 3*n+5"},
		{"sql", "final", "return sum+n+1"},
		{"sync", "mutex", "return 2*(results[0]+results[1])"},
		{"sync", "mutex", "var mu sync.Mutex; s:=0; wg.Go(func(){mu.Lock();s=2*(results[0]+results[1]);mu.Unlock()});wg.Wait();return s"},
		{"sync", "repeat", "wg.Go(func(){});wg.Wait();return 2*results[0]+results[1]"},
		{"goroutines", "workers", "return n+square"},
		{"goroutines", "workers", "go func(){result<-square+n}(); return <-result"},
		{"slices", "clone", "window[0]+=5;return 2*window[0]-5"},
		{"slices", "clone", "c:=append([]int(nil),window...);window[0]+=5;return c[0]+window[0]"},
	} {
		for _, q := range course.Challenges(tc.stage, 1) {
			if q.ID != tc.id {
				continue
			}
			head, _, _ := strings.Cut(q.Solution, "func Solve(")
			src := fmt.Sprintf("%sfunc Solve(n int) int {\n%s\n%s\n}\nfunc main(){fmt.Println(Solve(%d))}", head, course.WorkshopSetup(tc.stage), tc.body, q.Cases[0].Input)
			r, err := Evaluate(t.Context(), func(ctx context.Context, s string) (runner.Result, error) { return d.Run(ctx, runner.Job{Source: s}) }, tc.stage, tc.id, 1, src)
			if err != nil || r.Public.Output != q.Expected || r.passed || r.Checks == nil || r.Checks.Total != len(q.Cases) || r.Checks.Hint == "" {
				t.Errorf("%s %v %+v", tc.stage, err, r)
			}
		}
	}
}

func TestNamedResultDocker(t *testing.T) {
	if os.Getenv("STUDY_TEST_RUNNER") != "true" {
		t.Skip("requires Docker")
	}
	d, err := runner.NewDocker(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	defer d.Close()
	for _, q := range course.Challenges("arrays", 1) {
		if q.ID != "total" {
			continue
		}
		src := fmt.Sprintf(`package main
import "fmt"
func studyProbe() {}
func Solve(n int) (sum int) {
%s
for _,x:=range a {sum+=x}
return
}
func main(){fmt.Println(Solve(%d))}`, course.WorkshopSetup("arrays"), q.Cases[0].Input)
		r, err := Evaluate(t.Context(), func(ctx context.Context, s string) (runner.Result, error) { return d.Run(ctx, runner.Job{Source: s}) }, "arrays", q.ID, 1, src)
		if err != nil || !r.Correct("arrays", q.ID, 1, src) {
			t.Fatalf("%v %+v", err, r.Checks)
		}
		return
	}
	t.Fatal("missing arrays/total")
}

func TestWorkshopHelperCalls(t *testing.T) {
	for _, tc := range []struct {
		stage, id, body string
		want            bool
	}{
		{"context", "select", "_ = func(){select{case <-ctx.Done():default:}};if ctx.Err()!=nil{return 2*remaining};return 0", false},
		{"context", "select", "check:=func()int{select{case <-ctx.Done():return 2*remaining;default:return 0}};return check()", true},
		{"goroutines", "workers", "spawn:=func(x int){go func(){result<-x}()};spawn(n);spawn(square);return <-result+<-result", true},
		{"goroutines", "workers", "var spawn=func(x int){go func(){result<-x}()};for _,x:=range []int{n,square}{spawn(x)};return <-result+<-result", true},
		{"goroutines", "workers", "other:=make(chan int);go func(){other<-square}();go func(){other<-n}();return <-other+<-other", false},
		{"sync", "mutex", "var mu sync.Mutex;s:=0;add:=func(x int){wg.Go(func(){mu.Lock();defer mu.Unlock();s+=2*x})};add(results[0]);add(results[1]);wg.Wait();return s", true},
	} {
		for _, q := range course.Challenges(tc.stage, 1) {
			if q.ID != tc.id {
				continue
			}
			head, _, _ := strings.Cut(q.Solution, "func Solve(")
			src := fmt.Sprintf("%sfunc Solve(n int) int {\n%s\n%s\n}\nfunc main(){fmt.Println(Solve(%d))}", head, course.WorkshopSetup(tc.stage), tc.body, q.Cases[0].Input)
			_, hint := program(tc.stage, q.ID, src, q.Cases)
			if (hint == "") != tc.want {
				t.Errorf("%s/%s %s: %q", tc.stage, q.ID, tc.body, hint)
			}
		}
	}
}

func TestFinalVariantRequirements(t *testing.T) {
	for _, tc := range []struct {
		stage   string
		variant int
		body    string
		want    bool
	}{
		{"sync", 1, "return results[0]+results[1]", true},
		{"sync", 2, "results[1]+=4;return results[0]+results[1]", false},
		{"sync", 2, "wg.Wait();results[1]+=4;return results[0]+results[1]", false},
		{"sync", 2, "wg.Go(func(){results[1]+=4});return results[0]+results[1]", false},
		{"sync", 2, "wg.Go(func(){results[1]+=4});wg.Wait();return results[0]+results[1]", true},
		{"sync", 2, "wg.Add(1);go func(){defer wg.Done();results[1]+=4}();wg.Wait();return results[0]+results[1]", true},
		{"methods", 1, "wallet.Add(n);return wallet.Balance", true},
		{"methods", 2, "wallet.Add(4);return 2*wallet.Balance", false},
		{"methods", 2, "wallet.Add(4);return wallet.Double()", true},
		{"strings", 1, "return len(s)+len([]rune(s))-1", false},
		{"strings", 1, `return len(strings.ReplaceAll(s,"Я","abc"))`, true},
		{"strings", 2, `return len(strings.Replace(s,"Я","****",-1))`, true},
	} {
		tasks := course.Challenges(tc.stage, tc.variant)
		q := tasks[len(tasks)-1]
		if q.ID != "final" {
			t.Fatal(tc.stage)
		}
		head, _, _ := strings.Cut(q.Solution, "func Solve(")
		src := fmt.Sprintf("%sfunc Solve(n int) int {\n%s\n%s\n}\nfunc main(){fmt.Println(Solve(%d))}", head, course.WorkshopSetup(tc.stage), tc.body, q.Cases[0].Input)
		_, hint := privateProgram(tc.stage, q.ID, src, q.Cases, tc.variant, course.Probe(tc.stage, q.ID, tc.variant, q.Cases))
		if (hint == "") != tc.want {
			t.Errorf("%s v%d %s: %q", tc.stage, tc.variant, tc.body, hint)
		}
	}
}
