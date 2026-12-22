package course

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
)

// Only the checked-in, authored examples are compiled here. Learner code
// always goes through the isolated runner.
func TestLessonPredictions(t *testing.T) {
	seen := 0
	var program, want strings.Builder
	program.WriteString("package main\nimport (\"fmt\";\"strings\";\"sync\";\"strconv\";\"bufio\";\"context\";\"encoding/json\";\"errors\";\"time\";\"net/http/httptest\")\nfunc main(){\n")
	for _, m := range Catalog().Modules {
		for _, stage := range m.Stages {
			for _, l := range stage.Lessons {
				n := l.Walkthrough.Guide.Experiment
				if err := n.validate(l.Walkthrough.Guide.Choices); err != nil {
					t.Fatalf("%s: %v", l.ID, err)
				}
				fmt.Fprintf(&program, "fmt.Println(%q)\nfunc(){\n%s\n}()\n", l.ID, n.Example)
				fmt.Fprintln(&want, l.ID)
				fmt.Fprintln(&want, n.Outputs[n.Correct])
				seen++
			}
		}
	}
	if len(experiments) != seen {
		t.Fatal("orphaned experiments")
	}
	path := filepath.Join(t.TempDir(), "examples.go")
	if err := os.WriteFile(path, []byte(program.String()+"}\n"), 0600); err != nil {
		t.Fatal(err)
	}
	out, err := exec.Command("go", "run", path).CombinedOutput()
	if err != nil || string(out) != want.String() {
		t.Fatalf("%v\n%s\nwant\n%s", err, out, want.String())
	}
}

func TestExamReviewPointsToCoveredLessons(t *testing.T) {
	for _, alternate := range []bool{false, true} {
		bank := Exam(alternate)
		answers := make([]*int, len(bank))
		for i, q := range bank {
			if _, ok := experiments[q.topic.Lesson]; !ok || q.topic.Skill == "" {
				t.Fatalf("missing lesson for %q", q.Prompt)
			}
			answers[i] = &bank[i].correct
		}
		if review, ok := ReviewExam(answers, alternate); !ok || len(review) > 0 {
			t.Fatal(review)
		}
		for i, q := range bank {
			wrong := (q.correct + 1) % 3
			answers[i] = &wrong
			review, ok := ReviewExam(answers, alternate)
			if ok || len(review) != 1 || review[0] != q.topic {
				t.Fatalf("incorrect review for question %d: %v", i, review)
			}
			answers[i] = &bank[i].correct
		}
	}
}

func TestTranslatedExamplesKeepCode(t *testing.T) {
	code := regexp.MustCompile("`[^`]+`")
	tokens := func(text ExperimentText) []string {
		parts := code.FindAllString(text.Why+" "+text.How+" "+text.Experiment, -1)
		slices.Sort(parts)
		return parts
	}
	for id, note := range experiments {
		english := tokens(note.Text["en"])
		for locale, prose := range note.Text {
			if locale != "ru" && !slices.Equal(tokens(prose), english) {
				t.Errorf("%s/%s changed an inline code sample", id, locale)
			}
		}
	}
	for _, file := range []string{"experiments.json", "coaching_locale.go"} {
		data, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		if regexp.MustCompile("[▁�]|<unk>").Match(data) {
			t.Errorf("unprocessed translation in %s", file)
		}
	}
}
