package course

import (
	"fmt"
	"os"
	"strings"
	"testing"

	"github.com/lnked/study/api/internal/runner"
)

func TestWorkshopCoverage(t *testing.T) {
	c := Catalog()
	for _, m := range c.Modules[1:] {
		for _, s := range m.Stages {
			if len(s.Lessons) != 1 || len(Challenges(s.ID, 1)) != 8 {
				t.Error(s.ID)
				continue
			}
			w := s.Lessons[0].Walkthrough
			lines := strings.Split(w.Code, "\n")
			if !strings.Contains(lines[w.Steps[2].Line-1], "fmt.Println(") {
				t.Errorf("%s output line", s.ID)
			}
		}
	}
}

// Each batch has a single import list and one set of package declarations.
// IIFEs keep returns, defers and local variables isolated between solutions.
func TestWorkshopSolutionsDocker(t *testing.T) {
	if os.Getenv("STUDY_TEST_RUNNER") != "true" {
		t.Skip("requires local runner")
	}
	d, err := runner.NewDocker(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	defer d.Close()
	for _, m := range Catalog().Modules[1:] {
		for _, s := range m.Stages {
			t.Run(s.ID, func(t *testing.T) {
				w := s.Lessons[0].Walkthrough
				code, want := solutionBatch(t, s.ID, &w, 1, 2)
				got, err := d.Run(t.Context(), runner.Job{Source: code})
				if err != nil || got.Status != "ok" || got.Output != want {
					t.Fatalf("%v %s: %q, want %q", err, got.Status, got.Output, want)
				}
			})
		}
	}
}

func TestRedirectKeepsOriginalParity(t *testing.T) {
	for _, v := range []int{2, 49} {
		found := false
		for _, q := range Challenges("pointers", v) {
			if q.ID != "redirect" {
				continue
			}
			found = true
			before, after, ok := strings.Cut(q.Solution, "p = &n")
			if !ok || !strings.Contains(before, "inputWasOdd := n%2 != 0") || !strings.Contains(after, "if inputWasOdd {") {
				t.Fatalf("variant %d must capture parity before redirecting the pointer", v)
			}
			for _, c := range q.Cases {
				if c.Expected != fmt.Sprintln(3*c.Input+4+(c.Input%2)*v) {
					t.Fatalf("variant %d, original n=%d: %q", v, c.Input, c.Expected)
				}
			}
		}
		if !found {
			t.Fatal("missing redirect task")
		}
	}
}
