package course

import (
	"reflect"
	"testing"
)

func TestInvalidWalkthrough(t *testing.T) {
	for name, change := range map[string]func(*Walkthrough){
		"invalid code":        func(w *Walkthrough) { w.Code = "package main\nfunc {" },
		"missing main":        func(w *Walkthrough) { w.Code = "package main" },
		"line zero":           func(w *Walkthrough) { w.Steps[0].Line = 0 },
		"line beyond code":    func(w *Walkthrough) { w.Steps[0].Line = 99 },
		"blank line":          func(w *Walkthrough) { w.Steps[0].Line = 2 },
		"missing explanation": func(w *Walkthrough) { w.Steps[0].Explanation = " " },
		"nil variables":       func(w *Walkthrough) { w.Steps[0].Variables = nil },
		"repeated variable":   func(w *Walkthrough) { w.Steps[0].Variables = []Variable{{"n", "1"}, {"n", "2"}} },
		"lost output":         func(w *Walkthrough) { w.Steps[0].Output = "unexpected" },
		"missing hint":        func(w *Walkthrough) { w.Hints[2] = " " },
		"missing mistake":     func(w *Walkthrough) { w.Mistake = "" },
		"one choice":          func(w *Walkthrough) { w.Exercise.Choices = []string{w.Exercise.answer} },
		"duplicate choices":   func(w *Walkthrough) { w.Exercise.Choices[0] = w.Exercise.Choices[1] },
		"missing answer":      func(w *Walkthrough) { w.Exercise.answer = "none" },
		"empty choice":        func(w *Walkthrough) { w.Exercise.Choices[0] = " " },
	} {
		t.Run(name, func(t *testing.T) {
			c := Catalog()
			change(&c.Modules[0].Stages[0].Lessons[0].Walkthrough)
			if err := c.Validate(); err == nil {
				t.Fatal("invalid walkthrough accepted")
			}
		})
	}
}

func TestLoopTrace(t *testing.T) {
	w := Catalog().Modules[0].Stages[3].Lessons[0].Walkthrough
	lines := []int{6, 7, 8, 7, 8, 7, 8, 7, 10}
	sums := []string{"0", "0", "1", "1", "3", "3", "6", "6", "6"}
	indices := []string{"", "1", "1", "2", "2", "3", "3", "4", ""}
	if len(w.Steps) != len(lines) {
		t.Fatal("unexpected step count")
	}
	for i, step := range w.Steps {
		want := []Variable{{"sum", sums[i]}}
		if indices[i] != "" {
			want = append(want, Variable{"i", indices[i]})
		}
		output := ""
		if i == len(lines)-1 {
			output = "6\n"
		}
		if step.Line != lines[i] || !reflect.DeepEqual(step.Variables, want) || step.Output != output {
			t.Fatalf("unexpected step %d: %+v", i+1, step)
		}
	}
}
