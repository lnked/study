package course

import (
	"errors"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"strings"
)

type Walkthrough struct {
	Guide        Guide             `json:"guide"`
	ReadingNotes map[string]string `json:"readingNotes,omitempty"`
	Hints        [3]string         `json:"-"`
	Code         string            `json:"code"`
	Steps        []Step            `json:"steps"`
	Mistake      string            `json:"mistake"`
	Exercise     Exercise          `json:"exercise"`
}

type Step struct {
	Line        int        `json:"line"`
	Explanation string     `json:"explanation"`
	Variables   []Variable `json:"variables"`
	Output      string     `json:"output"`
}

type Variable struct {
	Name  string `json:"name"`
	Value string `json:"value"`
}

type Exercise struct {
	Question              string   `json:"question"`
	Choices               []string `json:"choices"`
	answer, success, hint string
}

type Result struct {
	Correct  bool   `json:"correct"`
	Feedback string `json:"feedback"`
}

var ErrChoice = errors.New("invalid choice")

func (e Exercise) Check(choice int) (Result, error) {
	if choice < 0 || choice >= len(e.Choices) {
		return Result{}, ErrChoice
	}
	if e.Choices[choice] == e.answer {
		return Result{true, e.success}, nil
	}
	return Result{false, e.hint}, nil
}

func (w Walkthrough) validate() error {
	file, err := parser.ParseFile(token.NewFileSet(), "main.go", w.Code, 0)
	if err != nil || file.Name.Name != "main" {
		return errors.New("invalid Go example")
	}
	var main bool
	for _, decl := range file.Decls {
		if fn, ok := decl.(*ast.FuncDecl); ok && fn.Recv == nil && fn.Name.Name == "main" && fn.Body != nil {
			main = true
		}
	}
	if !nonempty(w.Hints[:]) || !main || len(w.Steps) == 0 || strings.TrimSpace(w.Mistake) == "" {
		return errors.New("incomplete walkthrough")
	}
	lines := strings.Split(w.Code, "\n")
	output := ""
	for i, s := range w.Steps {
		if s.Line < 1 || s.Line > len(lines) || strings.TrimSpace(lines[s.Line-1]) == "" || strings.TrimSpace(s.Explanation) == "" || s.Variables == nil || !strings.HasPrefix(s.Output, output) {
			return fmt.Errorf("invalid step %d", i+1)
		}
		names := map[string]bool{}
		for _, v := range s.Variables {
			if !token.IsIdentifier(v.Name) || names[v.Name] || strings.TrimSpace(v.Value) == "" {
				return fmt.Errorf("invalid variable at step %d", i+1)
			}
			names[v.Name] = true
		}
		output = s.Output
	}
	e := w.Exercise
	if !nonempty([]string{e.Question, e.answer, e.success, e.hint}) || len(e.Choices) < 2 || !nonempty(e.Choices) {
		return errors.New("incomplete exercise")
	}
	seen := map[string]bool{}
	for _, choice := range e.Choices {
		if strings.TrimSpace(choice) != choice || seen[choice] {
			return errors.New("invalid choice")
		}
		seen[choice] = true
	}
	if !seen[e.answer] {
		return errors.New("missing correct choice")
	}
	return nil
}
