// Package grading runs the learner's program and a separate, private set of
// function calls. Expected answers never enter the sandbox.
package grading

import (
	"context"
	"errors"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"strings"

	"github.com/lnked/study/api/internal/course"
	"github.com/lnked/study/api/internal/runner"
)

// Checks contains only information safe to show in the browser. All entries
// after the example refer to private cases, never to their values.
type Checks struct {
	Total  int    `json:"total"`
	Passed []bool `json:"passed"`
	Hint   string `json:"hint,omitempty"`
}

type Result struct {
	Public              runner.Result `json:"-"`
	Checks              *Checks       `json:"-"`
	stage, task, source string
	variant             int
	passed              bool
}

func (r Result) Correct(stage, task string, variant int, source string) bool {
	return r.passed && stage == r.stage && task == r.task && variant == r.variant && source == r.source
}

func Evaluate(ctx context.Context, run runner.Execute, stage, id string, variant int, source string) (Result, error) {
	for _, task := range course.Challenges(stage, variant) {
		if task.ID == id {
			return check(ctx, run, stage, variant, task, source)
		}
	}
	return Result{}, errors.New("unknown challenge")
}

func check(ctx context.Context, run runner.Execute, stage string, variant int, task course.Challenge, source string) (Result, error) {
	r := Result{stage: stage, task: task.ID, source: source, variant: variant}
	if stage != "intro" && (len(task.Cases) < 2 || task.Cases[0].Expected != task.Expected) {
		return Result{}, errors.New("missing challenge cases")
	}
	public, err := run(ctx, source)
	if err != nil {
		return Result{}, err
	}
	r.Public = public
	if public.Status != "ok" {
		return r, nil
	}
	matches := public.Output == task.Expected
	if stage == "intro" {
		r.passed = matches
		return r, nil
	}
	checks := &Checks{Total: len(task.Cases), Passed: []bool{matches}}
	r.Checks = checks
	if !matches {
		return r, nil
	}
	harness, hint := program(stage, task.ID, source, task.Cases)
	if hint != "" {
		checks.Hint = hint
		return r, nil
	}
	if err := ctx.Err(); err != nil {
		return Result{}, err
	}
	private, err := run(ctx, harness)
	if err != nil {
		return Result{}, err
	}
	// A panic, compiler message or arbitrary program output may contain test
	// inputs. Never forward diagnostics from this execution to the client.
	if private.Status != "ok" {
		checks.Hint = map[string]string{
			"timeout":       "Проверка превысила лимит времени. Проверьте, завершается ли цикл при других значениях n.",
			"compile_error": "Не удалось вызвать Solve. Сохраните импорт fmt и сигнатуру функции из шаблона.",
			"output_limit":  "Слишком много вывода. Верните результат из Solve через return.",
		}[private.Status]
		if checks.Hint == "" {
			checks.Hint = "Программа завершилась с ошибкой на другом входе. Проверьте границы и деление на ноль."
		}
		return r, nil
	}
	lines := strings.SplitAfter(private.Output, "\n")
	if len(lines) != len(task.Cases)+1 || lines[len(lines)-1] != "" {
		checks.Hint = "Верните значение из Solve. Уберите дополнительные вызовы печати из функции."
		return r, nil
	}
	r.passed = true
	checks.Passed = nil
	for i, c := range task.Cases {
		ok := lines[i] == c.Expected
		checks.Passed = append(checks.Passed, ok)
		r.passed = r.passed && ok
	}
	if !checks.Passed[0] {
		checks.Hint = "Вывод main совпал с примером, но Solve вернула другой результат для того же аргумента."
	} else if !r.passed {
		checks.Hint = "Пример пройден. Проверьте, как результат зависит от аргумента n, и попробуйте другие значения."
	}
	return r, nil
}

func singleType(list *ast.FieldList, want string) bool {
	if list == nil || len(list.List) != 1 || len(list.List[0].Names) > 1 {
		return false
	}
	id, ok := list.List[0].Type.(*ast.Ident)
	return ok && id.Name == want
}

// Parse only bounded source that already compiled in the sandbox. Never
// execute or type-check learner code in the API process.
func program(stage, id, source string, cases []course.Case) (string, string) {
	set := token.NewFileSet()
	file, err := parser.ParseFile(set, "main.go", source, parser.SkipObjectResolution)
	if err != nil {
		return "", "Проверьте синтаксис программы."
	}
	var main, solve *ast.FuncDecl
	for _, d := range file.Decls {
		f, ok := d.(*ast.FuncDecl)
		if !ok || f.Recv != nil || f.Body == nil {
			continue
		}
		switch f.Name.Name {
		case "main":
			main = f
		case "Solve":
			solve = f
		}
	}
	ret := "int"
	if stage == "conditions" {
		ret = "string"
	}
	if main == nil || solve == nil || solve.Type.TypeParams != nil || !singleType(solve.Type.Params, "int") || !singleType(solve.Type.Results, ret) {
		return "", "Сохраните main и объявите func Solve(n int) " + ret + ". Верните результат через return."
	}
	if hint := structureHint(stage, id, solve.Body); hint != "" {
		return "", hint
	}
	var body strings.Builder
	body.WriteString("{\n")
	for _, c := range cases {
		fmt.Fprintf(&body, "fmt.Println(Solve(%d))\n", c.Input)
	}
	body.WriteString("}")
	// Offsets must use physical bytes even for files with //line directives.
	pos := set.File(main.Body.Pos())
	code := source[:pos.Offset(main.Body.Pos())] + body.String() + source[pos.Offset(main.Body.End()):]
	if len(code) > runner.MaxSource {
		return "", "Сократите программу, чтобы оставить место для проверочных вызовов Solve."
	}
	return code, ""
}
