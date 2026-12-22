package course

import (
	"fmt"
	"strconv"
	"strings"
)

// Workshops share the running example between the trace and practice.
// Each problem has an independent expected value, not one computed by the learner's code.
type workshop struct {
	title, intro, pitfall        string
	imports, declarations, setup string
	tasks                        [3]problem
}
type problem struct {
	title, goal, expression string
	factor, offset          int
}

func (p problem) answer(n int) string { return strconv.Itoa(n*p.factor + p.offset) }
func (w workshop) header() string {
	head := "package main\n\nimport \"fmt\"\n"
	for _, dep := range strings.Fields(w.imports) {
		head += "import " + strconv.Quote(dep) + "\n"
	}
	if w.declarations != "" {
		head += "\n" + w.declarations + "\n"
	}
	return head
}
func (w workshop) source(n int, expression string) string {
	return w.header() + fmt.Sprintf("\nfunc main() {\n    n := %d\n    ", n) + strings.ReplaceAll(w.setup, "\n", "\n    ") + "\n    fmt.Println(" + expression + ")\n}\n"
}
func (w workshop) lesson(id string) Lesson {
	const n = 6
	p := w.tasks[0]
	code := w.source(n, p.expression)
	line := strings.Count(code[:strings.Index(code, "    n :=")], "\n") + 1
	output := p.answer(n)
	last := strings.Count(code, "\n") - 1
	choices := []string{p.answer(9), p.answer(6), p.answer(10)}
	position := 0
	for _, c := range id {
		position = (position + int(c)) % len(choices)
	}
	choices[0], choices[position] = choices[position], choices[0]
	vars := []Variable{{"n", strconv.Itoa(n)}}
	return Lesson{ID: id + "-lab", Title: w.title, Text: w.intro, Walkthrough: Walkthrough{
		Code: code, Mistake: w.pitfall, Hints: [3]string{w.intro, p.goal, "Проследите, какие аргументы получает fmt.Println."},
		Steps: []Step{
			{line, "Начинаем с n = 6. Посмотрите, где это число используется ниже.", vars, ""},
			{last - 1, w.intro, vars, ""},
			{last, p.goal + " В этом примере результат равен " + output + ".", vars, output + "\n"},
		}, Exercise: Exercise{"Что выведет этот пример, если заменить n на 9?", choices, p.answer(9), "Верно. " + p.goal, w.pitfall},
	}}
}

// Keep the three original task IDs and their relative order for existing credit.
// Each new problem has its own reference calculation, separate from the Go source.
func (w workshop) challenges(stage string, v int) []Challenge {
	extra := workshopPractice[stage]
	base := func(i int, id string) numericTask {
		if id == "final" && v > 1 {
			return replacement(stage, v, w.tasks[i].title)
		}
		p := w.tasks[i]
		expr := p.expression
		if stage == "generics" && id == "final" {
			expr = "int(" + expr + ")"
		}
		return numericTask{id, p.title, p.goal, "return " + expr, func(n int) int { return n*p.factor + p.offset }}
	}
	specs := []numericTask{base(0, "repair"), base(1, "extend")}
	specs = append(specs, extra.tasks[:]...)
	specs = append(specs, base(2, "final"))
	setup := WorkshopSetup(stage) + "\n"
	out := make([]Challenge, 0, len(specs))
	for i, s := range specs {
		s = numericVariant(s, v)
		n := 7 + 3*((v-1)%30) + i
		q := solveTask(s.id, s.title, "Дано целое n ≥ 1. "+s.goal, "int", n, workshopInputs(stage, s.id, v), func(x int) string { return strconv.Itoa(s.answer(x)) })
		q.Kind = "Написать программу"
		starter := "// Используйте подготовленные данные вместо нуля.\nreturn 0"
		switch s.id {
		case "repair":
			q.Kind = "Исправить ошибку"
			starter = "return -n"
		case "extend":
			q.Kind = "Дополнить код"
		case "final":
			q.Kind = "Контрольная"
		}
		if extra.local != "" {
			starter = "_ = " + extra.local + " // Уберите эту строку, когда используете переменную.\n" + starter
		}
		q.Feedback = w.pitfall
		q.Hints = [3]string{extra.tip, traceHint(q.Cases, s.answer), w.pitfall}
		q.retryHint(v)
		q.programs(w.header(), setup+"// Решение\n"+starter, setup+s.body, "int")
		out = append(out, q)
	}
	return out
}

// Probe both sides of each discontinuity, even when the public example moves.
func workshopInputs(stage, id string, v int) []int {
	switch stage + "/" + id {
	case "testing/failures":
		return []int{1, 2, 3, 4, 5, 9}
	case "sql/having":
		return []int{1, 3, 7, 8, 9, 10}
	case "auth/limit":
		return []int{1, 2, 5, 6, 7, 8}
	case "backend/filter", "docker/cap":
		return []int{1, 7, 8, 9, 10, 11}
	case "docker/scale":
		return []int{1, 3, 4, 5, 8, 9}
	case "http/chunks":
		return []int{1, 2, 3, 4, 5, 6}
	case "packages/binary":
		return []int{1, 2, 3, 4, 6, 7}
	case "errors/final":
		if v > 1 {
			k := replacementParameter(v)
			return []int{1, 2, k - 1, k, k + 1, 60}
		}
	}
	return []int{1, 2, 3, 9, 10, 31}
}

const traceInstruction = "Проследите вычисления вручную. Сравните результат с примерами ниже."

// Give two new examples without disclosing any grading input.
func traceHint(cases []Case, answer func(int) int) string {
	used := map[int]bool{}
	for _, c := range cases {
		used[c.Input] = true
	}
	examples := []string{traceInstruction}
	for n := 1; len(examples) < 3; n++ {
		if !used[n] {
			examples = append(examples, fmt.Sprintf("Solve(%d) → %d", n, answer(n)))
		}
	}
	return strings.Join(examples, " · ")
}
