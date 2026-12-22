package course

import (
	"encoding/json"
	"fmt"
	"go/ast"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"os"
	"strings"
	"testing"

	"github.com/lnked/study/api/internal/runner"
)

func TestAssessmentCatalog(t *testing.T) {
	for _, module := range Catalog().Modules {
		for _, stage := range module.Stages {
			first := Challenges(stage.ID, 1)
			if len(stage.Lessons) == 0 && len(first) == 0 {
				continue
			}
			want := 10
			if _, ok := workshops[stage.ID]; ok {
				want = 8
			}
			if len(first) != want {
				t.Fatalf("%s needs assessment material", stage.ID)
			}
			ids := map[string]bool{}
			hintSets := map[[3]string]bool{}
			for i, q := range first {
				if !validID.MatchString(q.ID) || ids[q.ID] || q.Control != (i == want-1) || !nonempty(q.Hints[:]) || !nonempty([]string{q.Kind, q.Feedback, q.Starter, q.Title, q.Prompt, q.Expected, q.Solution}) {
					t.Fatalf("invalid task %s/%s", stage.ID, q.ID)
				}
				ids[q.ID] = true
				hintSets[q.Hints] = true
				if want == 8 && ((i == 0 && q.ID != "repair") || (i == 1 && q.ID != "extend") || (i == 7 && q.ID != "final")) {
					t.Fatalf("workshop ID changed for %s", stage.ID)
				}
			}
			if len(hintSets) < 2 {
				t.Fatalf("%s repeats the same hints for every challenge", stage.ID)
			}
			targets := map[string]bool{}
			var previous [][]Challenge
			for v := 1; v <= 50; v++ {
				current := Challenges(stage.ID, v)
				for i, next := range current {
					q := first[i]
					if next.ID != q.ID || next.Control != q.Control || v > 1 && next.Solution == q.Solution {
						t.Fatalf("bad variant %s/%s #%d", stage.ID, q.ID, v)
					}
					if next.Starter == next.Solution {
						t.Fatal("starter reveals solution")
					}
					if stage.ID == "intro" {
						if targets[next.Expected] {
							t.Fatalf("repeated printing target for %s #%d", next.ID, v)
						}
						targets[next.Expected] = true
						if next.Cases != nil {
							t.Fatal("printing must not use Solve")
						}
					} else {
						checkCases(t, stage.ID, next)
						if want == 10 {
							hint := next.Hints[2]
							if hint == "" || strings.ContainsAny(hint, "=+*/%<>|&{}") || strings.Contains(hint, "return") {
								t.Fatalf("missing or code-based hint in %s/%s", stage.ID, next.ID)
							}
						}
						for prior, tasks := range previous {
							if !distinctResults(tasks[i], next) {
								t.Errorf("%s/%s variants %d and %d have no distinguishing shared case", stage.ID, next.ID, prior+1, v)
							}
						}
						if stage.ID == "loops" && next.ID == "product" {
							for _, c := range next.Cases {
								if c.Input < 0 || c.Input > 12 {
									t.Fatal("factorial outside safe range")
								}
							}
						}
					}
					for _, src := range []string{next.Starter, next.Solution} {
						if _, err := parser.ParseFile(token.NewFileSet(), "main.go", src, 0); err != nil {
							t.Fatal(err)
						}
					}
				}
				previous = append(previous, current)
			}
		}
	}
}

func checkCases(t *testing.T, stage string, q Challenge) {
	t.Helper()
	if len(q.Cases) < 5 || len(q.Cases) > 7 || q.Cases[0].Expected != q.Expected {
		t.Fatalf("invalid public case %s/%s", stage, q.ID)
	}
	results := map[string]bool{}
	inputs := map[int]bool{}
	for _, c := range q.Cases {
		if inputs[c.Input] || !strings.HasSuffix(c.Expected, "\n") || strings.Count(c.Expected, "\n") != 1 {
			t.Fatalf("invalid case %s/%s", stage, q.ID)
		}
		inputs[c.Input] = true
		results[c.Expected] = true
	}
	if len(results) < 2 {
		t.Fatalf("a constant passes %s/%s", stage, q.ID)
	}
	signature := "func Solve(n int) int"
	if stage == "conditions" {
		signature = "func Solve(n int) string"
	}
	for _, src := range []string{q.Solution, q.Starter} {
		if !strings.Contains(src, signature) || !strings.Contains(src, fmt.Sprintf("fmt.Println(Solve(%d))", q.Cases[0].Input)) {
			t.Fatalf("incorrect template for %s/%s", stage, q.ID)
		}
	}
	if stage == "loops" && !strings.Contains(q.Solution, "for ") || stage == "conditions" && !strings.Contains(q.Solution, "if ") {
		t.Fatalf("required construct missing %s/%s", stage, q.ID)
	}
	data, err := json.Marshal(q)
	if err != nil || strings.Contains(string(data), `"Cases"`) {
		t.Fatal("private cases exposed")
	}
}

// Build the exact Docker payload without executing any example on the host.
// All starter bodies are compiled but never called.
func solutionBatch(t *testing.T, stage string, w *Walkthrough, variants ...int) (string, string) {
	t.Helper()
	var functions, calls, want strings.Builder
	head := ""
	if w != nil {
		_, body, ok := strings.Cut(w.Code, "func main() ")
		if !ok {
			t.Fatal("missing walkthrough entry")
		}
		calls.WriteString("func()" + strings.TrimSpace(body) + "()\n")
		want.WriteString(w.Steps[len(w.Steps)-1].Output)
	}
	for _, v := range variants {
		for i, q := range Challenges(stage, v) {
			name := fmt.Sprintf("solve%d_%d", v, i)
			if stage == "intro" {
				head = "package main\nimport \"fmt\"\n"
				for _, src := range []string{q.Starter, q.Solution} {
					_, body, ok := strings.Cut(src, "func main() ")
					if !ok {
						t.Fatal(q.ID)
					}
					if src == q.Starter {
						fmt.Fprintf(&functions, "func starter%s() %s\n", name, body)
					} else {
						calls.WriteString(body + "\n")
						want.WriteString(q.Expected)
					}
				}
				continue
			}
			add := func(src, label string) {
				prefix, rest, ok := strings.Cut(src, "func Solve(")
				if !ok || head != "" && head != prefix {
					t.Fatalf("incompatible declarations: %s/%s", stage, q.ID)
				}
				head = prefix
				body, _, found := strings.Cut(rest, "func main()")
				if !found {
					t.Fatal("missing main")
				}
				fmt.Fprintf(&functions, "func %s(%s\n", label, body)
			}
			add(q.Solution, name)
			add(q.Starter, "starter"+name)
			for _, c := range q.Cases {
				fmt.Fprintf(&calls, "fmt.Println(%s(%d))\n", name, c.Input)
				want.WriteString(c.Expected)
			}
			if v == 1 && q.Control && (stage == "contacts" || stage == "expenses") {
				n := q.Cases[0].Input
				broken := strings.Replace(q.Solution, `book["Аня"] = book["Анна"]`, "", 1)
				broken = strings.Replace(broken, `delete(book, "Анна")`, "", 1)
				badResult := 2*(n+5) - 1
				if stage == "expenses" {
					broken = strings.Replace(q.Solution, "totals[row.Group] +=", "totals[row.Group] =", 1)
					badResult = 4*n - 5
				}
				if broken == q.Solution {
					t.Fatal("mutation failed")
				}
				add(broken, "broken"+name)
				fmt.Fprintf(&calls, "fmt.Println(broken%s(%d))\n", name, n)
				fmt.Fprintln(&want, badResult)
			}
		}
	}
	code := head + functions.String() + "func main(){\n" + calls.String() + "}\n"
	if len(code) > runner.MaxSource {
		t.Fatalf("%s batch too large: %d", stage, len(code))
	}
	return code, want.String()
}

func TestSolutionTypes(t *testing.T) {
	conf := types.Config{Importer: importer.Default()}
	for _, m := range Catalog().Modules {
		for _, s := range m.Stages {
			if len(s.Lessons) == 0 {
				continue
			}
			var walk *Walkthrough
			if _, ok := workshops[s.ID]; ok {
				walk = &s.Lessons[0].Walkthrough
			}
			code, _ := solutionBatch(t, s.ID, walk, 1, 2)
			files := token.NewFileSet()
			file, err := parser.ParseFile(files, "main.go", code, 0)
			if err != nil {
				t.Fatalf("%s %v", s.ID, err)
			}
			if _, err := conf.Check("main", files, []*ast.File{file}, nil); err != nil {
				t.Fatalf("%s %v", s.ID, err)
			}
		}
	}
}

// Compile the course examples together in one isolated job per stage and variant.
func TestSolutionsDocker(t *testing.T) {
	if os.Getenv("STUDY_TEST_RUNNER") != "true" {
		t.Skip("set STUDY_TEST_RUNNER=true")
	}
	d, err := runner.NewDocker(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	defer d.Close()
	for _, w := range []Walkthrough{doubleValue(), safeDivision()} {
		got, err := d.Run(t.Context(), runner.Job{Source: w.Code})
		if err != nil || got.Status != "ok" || got.Output != w.Steps[len(w.Steps)-1].Output {
			t.Fatalf("walkthrough mismatch: %v %+v", err, got)
		}
	}
	for _, stage := range []string{"intro", "types", "conditions", "loops", "functions"} {
		for _, v := range []int{1, 2} {
			src, want := solutionBatch(t, stage, nil, v)
			got, err := d.Run(t.Context(), runner.Job{Source: src})
			if err != nil || got.Status != "ok" || got.Output != want {
				t.Fatalf("%s/%d: %v %+v want %q", stage, v, err, got, want)
			}
		}
	}
}

func TestPracticeFormats(t *testing.T) {
	for _, stage := range Catalog().Modules[0].Stages[:5] {
		kinds := map[string]bool{}
		for _, q := range Challenges(stage.ID, 1) {
			kinds[q.Kind] = true
		}
		if len(kinds) < 4 {
			t.Fatalf("missing exercise formats in %s", stage.ID)
		}
	}
}

func TestFunctionTrace(t *testing.T) {
	for _, tc := range []struct {
		w      Walkthrough
		lines  []int
		output string
	}{
		{doubleValue(), []int{10, 5, 6, 10, 11}, "12\n"},
		{safeDivision(), []int{16, 9, 10, 16, 17, 18, 19}, "деление на ноль\n"},
	} {
		if len(tc.w.Steps) != len(tc.lines) {
			t.Fatal("missing call or return")
		}
		for i, s := range tc.w.Steps {
			if s.Line != tc.lines[i] {
				t.Fatalf("unexpected step %d", i)
			}
		}
		if tc.w.Steps[len(tc.lines)-1].Output != tc.output {
			t.Fatal("wrong output")
		}
	}
}

func distinctResults(previous, next Challenge) bool {
	for _, a := range previous.Cases {
		for _, b := range next.Cases {
			if a.Input == b.Input && a.Expected != b.Expected {
				return true
			}
		}
	}
	return false
}

func TestBoundaryCases(t *testing.T) {
	for _, test := range []struct {
		stage, id string
		variant   int
		want      map[int]string
	}{
		{"testing", "failures", 1, map[int]string{3: "5", 4: "8", 5: "9"}},
		{"sql", "having", 1, map[int]string{7: "0", 8: "20", 9: "22"}},
		{"auth", "limit", 1, map[int]string{5: "0", 6: "15", 7: "17"}},
		{"backend", "filter", 1, map[int]string{7: "0", 8: "10", 9: "11", 10: "22", 11: "24"}},
		{"docker", "scale", 1, map[int]string{3: "1", 4: "1", 5: "2"}},
		{"docker", "cap", 1, map[int]string{9: "9", 10: "10", 11: "10"}},
		{"packages", "binary", 1, map[int]string{3: "5", 4: "6", 6: "6", 7: "7"}},
		{"http", "chunks", 1, map[int]string{2: "2", 3: "2", 4: "3"}},
		{"errors", "final", 48, map[int]string{49: "100", 50: "52", 51: "54"}},
		{"functions", "fahrenheit", 1, map[int]string{4: "39", 5: "41", 6: "42"}},
		{"functions", "final", 2, map[int]string{2: "144", 3: "214", 4: "288"}},
		{"types", "rest", 1, map[int]string{2: "22", 3: "30", 4: "41"}},
		{"loops", "count", 1, map[int]string{2: "0", 3: "1", 4: "1"}},
		{"loops", "final", 2, map[int]string{3: "6", 4: "14", 5: "19"}},
		{"conditions", "outside", 1, map[int]string{2: "снаружи", 3: "внутри", 7: "внутри", 8: "снаружи"}},
		{"conditions", "final", 5, map[int]string{1: "Маршрут 5 — отказ", 3: "Маршрут 5 — принят", 4: "Маршрут 5 — отказ", 9: "Маршрут 5 — принят", 11: "Маршрут 5 — отказ"}},
	} {
		got := map[int]string{}
		for _, q := range Challenges(test.stage, test.variant) {
			if q.ID == test.id {
				for _, c := range q.Cases {
					got[c.Input] = c.Expected
				}
			}
		}
		for n, want := range test.want {
			if got[n] != want+"\n" {
				t.Errorf("%s/%s variant %d input %d got %q want %q", test.stage, test.id, test.variant, n, got[n], want+"\n")
			}
		}
	}
}
