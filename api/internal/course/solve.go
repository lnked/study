package course

import (
	"fmt"
	"go/format"
	"strconv"
	"strings"
)

type numericTask struct {
	id, title, goal, body string
	answer                func(int) int
}

func solveTask(id, title, goal, result string, n int, boundaries []int, answer func(int) string) Challenge {
	q := Challenge{ID: id, Title: title, Control: id == "final"}
	q.Prompt = fmt.Sprintf("%s Реализуйте Solve(n int) %s для разных n. Пример в main использует n = %d. Печать оставьте в main.", goal, result, n)
	q.Expected = answer(n) + "\n"
	q.Cases = []Case{{n, q.Expected}}
	for _, x := range boundaries {
		if x != n {
			q.Cases = append(q.Cases, Case{x, answer(x) + "\n"})
		}
	}
	return q
}

func (q *Challenge) programs(head, starter, solution, result string) {
	if head == "" {
		head = "package main\n\nimport \"fmt\"\n"
	}
	program := func(body string) string {
		text := fmt.Sprintf("%s\nfunc Solve(n int) %s {\n%s\n}\n\nfunc main() { fmt.Println(Solve(%d)) }\n", head, result, body, q.Cases[0].Input)
		formatted, err := format.Source([]byte(text))
		if err != nil {
			panic(fmt.Sprintf("invalid authored task %s: %v", q.ID, err))
		}
		return string(formatted)
	}
	q.Starter = program(starter)
	q.Solution = program(solution)
}

func basicKind(i int) string {
	switch i {
	case 1:
		return "Исправить ошибку"
	case 2:
		return "Дополнить код"
	case 9:
		return "Контрольная"
	}
	return "Написать программу"
}

func basicTasks(stage string, n, v int, specs []numericTask) []Challenge {
	out := make([]Challenge, 0, len(specs))
	for i, s := range specs {
		s = numericVariant(s, v)
		inputs := []int{0, 1, 2, 3, 10, 79}
		switch stage + "/" + s.id {
		case "functions/fahrenheit":
			inputs = []int{0, 1, 4, 5, 6, 10}
		case "functions/final", "types/rest":
			inputs = []int{0, 1, 2, 3, 4, 7}
		}
		q := solveTask(s.id, s.title, s.goal, "int", n, inputs, func(x int) string { return strconv.Itoa(s.answer(x)) })
		q.Kind = basicKind(i)
		starter := "// Замените ноль результатом вычисления.\nreturn 0"
		if i == 1 {
			if stage == "types" {
				starter = "return n + 2"
			} else {
				starter = "return n - 3"
			}
		}
		if i == 2 && stage == "types" {
			starter = "minutes := n // Переведите часы в минуты.\nreturn minutes"
		}
		q.Feedback = "Проверьте порядок операций. При делении двух int дробная часть отбрасывается."
		q.Hints = [3]string{"Используйте аргумент n, он уже объявлен в заголовке функции.", "Посчитайте ответ вручную для n = 1 и n = 2.", boundaryHints[stage][s.id]}
		if stage == "types" && s.id == "pairs" {
			q.Hints = [3]string{"Нарисуйте пять предметов и соедините их по два. Что осталось?", boundaryHints[stage][s.id], "Сравните целочисленное деление и остаток на четырёх предметах. Какая операция даёт число полных групп?"}
		}
		if v == 1 && s.id == "final" {
			if stage == "types" {
				q.Hints[2] = "Сравните пустой заказ и заказ из одной книги. В обоих случаях доставка оплачивается один раз."
			} else {
				q.Hints[2] = "Для одной и двух посылок стоимость доставки одинакова. Меняется только плата за сами посылки."
			}
		}
		q.retryHint(v)
		q.programs("", starter, s.body, "int")
		out = append(out, q)
	}
	return out
}

// Keep resource-sensitive parameters (factorials, string lengths, goroutine
// counts) bounded. Each new block of control variants has a separate score
// offset, larger than the base results at the shared odd probe (1 or 3).
func retryBonus(id string, v int) int {
	if v == 1 {
		return 0
	}
	if id == "final" {
		return ((v - 2) / replacementCount) * 10000
	}
	return v
}

func numericVariant(s numericTask, v int) numericTask {
	bonus := retryBonus(s.id, v)
	if bonus == 0 {
		return s
	}
	s.goal += fmt.Sprintf(" Получите итоговый балл. Если исходное n нечётное, прибавьте к результату %d один раз. Для чётного n оставьте результат без изменений.", bonus)
	answer := s.answer
	s.answer = func(n int) int {
		result := answer(n)
		if n%2 != 0 {
			result += bonus
		}
		return result
	}
	// Preserve early returns and short declarations in multi-step exercises.
	if loop, ok := strings.CutSuffix(s.body, "\nreturn sum"); ok && strings.Count(s.body, "return") == 1 {
		s.body = loop + fmt.Sprintf("\nif inputWasOdd {sum+=%d}\nreturn sum", bonus)
	} else {
		value, simple := strings.CutPrefix(s.body, "return ")
		if !simple {
			value = "func() int {\n" + s.body + "\n}()"
		}
		s.body = fmt.Sprintf("score := %s\nif inputWasOdd {score+=%d}\nreturn score", value, bonus)
	}
	// The exercise may overwrite n, including through a pointer.
	s.body = "inputWasOdd := n%2 != 0\n" + s.body
	return s
}

func (q *Challenge) retryHint(v int) {
	if retryBonus(q.ID, v) > 0 {
		q.Hints[2] = "Запомните чётность исходного n до вычислений. " + q.Hints[2] + " При начислении бонуса используйте исходную чётность."
	}
}
