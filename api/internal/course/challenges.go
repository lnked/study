package course

import (
	"fmt"
	"strconv"
	"strings"
)

type Case struct {
	Input    int
	Expected string
}

// Challenge is private course material. Only the assessment projection is sent to a learner.
type Challenge struct {
	Cases                       []Case `json:"-"`
	Kind, Starter, Feedback     string
	ID, Title, Prompt, Expected string
	Control                     bool
	Solution                    string    `json:"-"`
	Hints                       [3]string `json:"-"`
}

// Variant numbers are assigned by the server, independently for each stable task ID.
func Challenges(stage string, variant int) []Challenge {
	if w, ok := workshops[stage]; ok && variant > 0 {
		return w.challenges(stage, variant)
	}
	if variant < 1 {
		return nil
	}
	switch stage {
	case "intro":
		tasks := printing(variant)
		for i := range tasks {
			preparePrinting(&tasks[i], i, variant)
		}
		return tasks
	case "types":
		return variables(variant)
	case "conditions":
		return conditions(variant)
	case "functions":
		return functionTasks(variant)
	case "loops":
		return loops(variant)
	}
	return nil
}

func exercise(id, title, prompt, output, body, idea, step string) Challenge {
	return Challenge{ID: id, Title: title, Prompt: prompt, Expected: output + "\n", Control: id == "final",
		Solution: "package main\n\nimport \"fmt\"\n\nfunc main() {\n\t" + strings.ReplaceAll(body, "\n", "\n\t") + "\n}\n",
		Hints:    [3]string{idea, step, "Сравните вывод построчно. Завершите последнюю строку вызовом fmt.Println, без дополнительной пустой строки."}}
}

var printingTips = map[string]string{
	"ticket":    "Проверьте позицию знака номера. Между ним и цифрой нет пробела.",
	"station":   "Завершите название станции переносом строки, затем напечатайте путь.",
	"quote":     "Различайте кавычки вокруг строки и кавычки внутри неё. Внутренние нужно экранировать.",
	"countdown": "Начните с наибольшего числа. Каждая следующая строка на единицу меньше.",
	"join":      "Если передать число и название двумя аргументами, Println добавит пробел.",
	"space":     "Вызов Println без аргументов оставляет пустую строку.",
	"path":      "В двойных кавычках пара обратных косых черт выводит одну.",
	"score":     "Соберите счёт одной строкой. Несколько аргументов Println добавят пробелы.",
	"box":       "Сравните первую и последнюю строки. Обе должны содержать по три дефиса.",
	"final":     "Проверьте дефис в номере рейса и латинскую букву после номера места.",
}

func printing(v int) []Challenge {
	n := strconv.Itoa(v)
	labels := []struct {
		id, title, prompt string
		lines             []string
	}{
		{"ticket", "Билет", "Напечатайте номер билета вместе со знаком №.", []string{"Билет №" + n}},
		{"station", "Две остановки", "Выведите название станции, затем номер пути с новой строки.", []string{"Лесная", "Путь " + n}},
		{"quote", "Кавычки", "Сохраните двойные кавычки вокруг названия.", []string{"Книга " + n + " \"Go\""}},
		{"countdown", "Обратный отсчёт", "Напечатайте три числа в убывающем порядке, каждое на своей строке.", []string{strconv.Itoa(v + 2), strconv.Itoa(v + 1), n}},
		{"join", "Одна строка", "Разделите номер и название ровно одним пробелом.", []string{n + " Go"}},
		{"space", "Пустая строка", "Между заголовком и текстом оставьте одну пустую строку.", []string{"Глава " + n, "", "Старт"}},
		{"path", "Путь к файлу", "Выведите путь с обратной косой чертой.", []string{"go\\lesson" + n}},
		{"score", "Табло", "Выведите счёт без пробелов вокруг двоеточия.", []string{n + ":" + strconv.Itoa(v+1)}},
		{"box", "Рамка", "Поместите число между двумя линиями из трёх дефисов.", []string{"---", n, "---"}},
		{"final", "Посадочный талон", "Соберите талон из трёх строк. Сохраните регистр и пробелы.", []string{"Рейс GO-" + strconv.Itoa(100+v), "Место " + strconv.Itoa(v+4) + "A", "Выход " + n}},
	}
	result := make([]Challenge, 0, len(labels))
	for _, l := range labels {
		calls := make([]string, len(l.lines))
		for i, line := range l.lines {
			calls[i] = "fmt.Println(" + strconv.Quote(line) + ")"
		}
		result = append(result, exercise(l.id, l.title, l.prompt, strings.Join(l.lines, "\n"), strings.Join(calls, "\n"),
			fmt.Sprintf("Посчитайте строки, включая пустые. Здесь их %d.", len(l.lines)),
			printingTips[l.id]))
	}
	return result
}

func variables(v int) []Challenge {
	specs := []numericTask{
		{"init", "Первая переменная", "Выведите значение n без изменений.", "return n", func(n int) int { return n }},
		{"double", "Удвоение", "Удвойте значение n.", "return n * 2", func(n int) int { return 2 * n }},
		{"minutes", "Перевод в минуты", "Сколько минут в n часах?", "return n * 60", func(n int) int { return n * 60 }},
		{"next", "Следующее число", "Увеличьте n на единицу.", "return n + 1", func(n int) int { return n + 1 }},
		{"pairs", "Полные пары", "Сколько полных пар получится из n предметов?", "return n / 2", func(n int) int { return n / 2 }},
		{"rest", "Остаток", "Припишите справа к числу n остаток от деления n на 3. Для этого умножьте число на 10 и прибавьте остаток.", "return n*10 + n%3", func(n int) int { return n*10 + n%3 }},
		{"square", "Площадь квадрата", "Найдите площадь квадрата со стороной n.", "return n * n", func(n int) int { return n * n }},
		{"change", "Сдача", "Из суммы 1000 вычтите стоимость n билетов по 12.", "return 1000 - 12*n", func(n int) int { return 1000 - 12*n }},
		{"mean", "Среднее", "Вычислите целую часть среднего между n и 11.", "return (n + 11) / 2", func(n int) int { return (n + 11) / 2 }},
		{"final", "Стоимость заказа", "Заказ содержит n книг по 80 и одну доставку за 35. Выведите итоговую стоимость.", "return n*80 + 35", func(n int) int { return n*80 + 35 }},
	}
	if v > 1 {
		k := replacementParameter(v)
		specs[9] = numericTask{"final", "Стоимость заказа", fmt.Sprintf("Каждая из n книг стоит 80 рублей. За каждую полную пару книг вычтите скидку %d рублей. Доставка стоит 35 рублей за весь заказ.", k), fmt.Sprintf("return n*80 + 35 - (n/2)*%d", k), func(x int) int { return 35 + 80*x - k*(x/2) }}
	}
	return basicTasks("types", 5+2*((v-1)%38), v, specs)
}
func functionTasks(v int) []Challenge {
	specs := []numericTask{
		{"double", "Удвоение", "Верните удвоенное значение.", "return n * 2", func(n int) int { return 2 * n }},
		{"offset", "Сдвиг", "Верните число на 3 больше аргумента.", "return n + 3", func(n int) int { return n + 3 }},
		{"square", "Квадрат", "Возведите аргумент в квадрат.", "return n * n", func(n int) int { return n * n }},
		{"penalty", "Штраф", "Вычтите из аргумента 2.", "return n - 2", func(n int) int { return n - 2 }},
		{"seconds", "Секундомер", "Переведите минуты в секунды.", "return n * 60", func(n int) int { return n * 60 }},
		{"perimeter", "Периметр", "Вычислите периметр квадрата со стороной n.", "return 4 * n", func(n int) int { return 4 * n }},
		{"triple", "Тройная цена", "Посчитайте стоимость трёх билетов по n рублей.", "return 3 * n", func(n int) int { return 3 * n }},
		{"fahrenheit", "Температура", "Умножьте n на 9, разделите на 5 целочисленно и прибавьте 32.", "return n*9/5 + 32", func(n int) int { return n*9/5 + 32 }},
		{"sum", "Сумма ряда", "Вычислите сумму от 1 до n по формуле n × (n + 1) / 2.", "return n * (n + 1) / 2", func(n int) int { return n * (n + 1) / 2 }},
		{"final", "Доставка заказа", "Посчитайте стоимость n посылок по 70 рублей и добавьте 120 рублей за доставку всего заказа.", "return n*70 + 120", func(n int) int { return 70*n + 120 }},
	}
	if v > 1 {
		k := replacementParameter(v)
		specs[9] = numericTask{"final", "Доставка заказа", fmt.Sprintf("Перевозка каждой из n посылок стоит 70 рублей. За каждую начатую группу из трёх посылок добавьте сбор %d рублей.", k), fmt.Sprintf("return n*70 + ((n+2)/3)*%d", k), func(x int) int { return k*((x+2)/3) + 70*x }}
	}
	return basicTasks("functions", 4+(v-1)%70, v, specs)
}
func conditions(v int) []Challenge {
	n := 7 + (v-1)%90
	specs := []struct {
		id, title, prompt, test, yes, no string
		ok                               func(int) bool
	}{
		{"even", "Чётность", "Проверьте, делится ли число на 2 без остатка.", "n%2 == 0", "чётное", "нечётное", func(n int) bool { return n%2 == 0 }},
		{"limit", "Вместимость", "Есть 8 мест. Поместятся ли все пассажиры?", "n <= 8", "да", "нет", func(n int) bool { return n <= 8 }},
		{"equal", "Точная сумма", "Проверьте, равно ли число 7.", "n == 7", "равно", "не равно", func(n int) bool { return n == 7 }},
		{"outside", "За пределами", "Находится ли число за пределами отрезка от 3 до 7?", "n < 3 || n > 7", "снаружи", "внутри", func(n int) bool { return n < 3 || n > 7 }},
		{"ten", "Две цифры", "Состоит ли число ровно из двух цифр?", "n >= 10 && n < 100", "да", "нет", func(n int) bool { return n >= 10 && n < 100 }},
		{"third", "Тройки", "Проверьте делимость на 3.", "n%3 == 0", "делится", "остаток", func(n int) bool { return n%3 == 0 }},
		{"week", "Новая неделя", "Первый день каждой недели имеет номер 1, 8, 15 и так далее. Это первый день?", "n%7 == 1", "начало", "другой день", func(n int) bool { return n%7 == 1 }},
		{"discount", "Скидка", "Скидка действует при покупке более 6 товаров.", "n > 6", "скидка", "обычная цена", func(n int) bool { return n > 6 }},
		{"pair", "Разбиение", "Получится ли разбить число на группы по 2 или по 3 без остатка?", "n%2 == 0 || n%3 == 0", "можно", "нельзя", func(n int) bool { return n%2 == 0 || n%3 == 0 }},
		{"final", "Доставка", "Курьер берёт от 5 до 10 посылок включительно, только нечётное количество. Примет ли он заказ?", "n >= 5 && n <= 10 && n%2 != 0", "принят", "отказ", func(n int) bool { return n >= 5 && n <= 10 && n%2 != 0 }},
	}
	boundaries := [][]int{
		{0, 1, 2, 3, 8, 9}, {0, 1, 7, 8, 9, 10}, {1, 5, 6, 7, 8, 9}, {2, 3, 4, 6, 7, 8}, {9, 10, 11, 99, 100, 101},
		{0, 2, 3, 4, 6, 7}, {1, 7, 8, 9, 14, 15}, {0, 1, 5, 6, 7, 8}, {1, 2, 3, 5, 6, 7}, {3, 4, 5, 6, 9, 11},
	}
	out := make([]Challenge, 0, len(specs))
	for i, s := range specs {
		if s.id == "final" && v > 1 {
			limit := 6 + (v-2)%4
			parity := v % 2
			label := []string{"чётное", "нечётное"}[parity]
			s.prompt = fmt.Sprintf("Курьер берёт от 3 до %d посылок включительно, только %s количество. Примет ли он заказ?", limit, label)
			s.test = fmt.Sprintf("n >= 3 && n <= %d && n%%2 == %d", limit, parity)
			s.ok = func(x int) bool { return x >= 3 && x <= limit && x%2 == parity }
			boundaries[i] = []int{2 - parity, 3, 4, limit - 1, limit, limit + 2}
		}
		if v > 1 {
			tag := fmt.Sprintf("Маршрут %d — ", v)
			s.prompt += " В отчёте укажите номер маршрута перед ответом в обеих ветвях."
			s.yes, s.no = tag+s.yes, tag+s.no
		}
		goal := fmt.Sprintf("%s Используйте if или switch. Если условие выполнено, верните «%s», иначе «%s».", s.prompt, s.yes, s.no)
		body := fmt.Sprintf("if %s { return %q }\nreturn %q", s.test, s.yes, s.no)
		starter := "// Добавьте проверку и обе ветви.\nreturn \"\""
		if i == 1 {
			starter = "if n<=8 {return \"нет\"};return \"да\""
		}
		if i == 2 {
			starter = "if n!=7 {return \"равно\"};return \"не равно\""
		}
		q := solveTask(s.id, s.title, goal, "string", n, boundaries[i], func(x int) string {
			if s.ok(x) {
				return s.yes
			}
			return s.no
		})
		q.Kind = basicKind(i)
		q.Feedback = "Проверьте обе ветви на границах. Возвращайте только текст, без значения n."
		q.Hints = [3]string{"Найдите число, для которого ответ меняется.", "Сравните n с границей либо проверьте остаток через %.", boundaryHints["conditions"][s.id]}
		q.programs("", starter, body, "string")
		out = append(out, q)
	}
	return out
}
func loops(v int) []Challenge {
	// Keep the number of iterations bounded even after many retries.
	n := 1 + (v+1)%12

	specs := []struct{ id, title, prompt, start, update string }{
		{"sum", "Сумма", "Прибавьте каждое число.", "0", "sum += i"},
		{"squares", "Квадраты", "Сложите квадраты чисел.", "0", "sum += i * i"},
		{"twice", "Удвоенные числа", "Сложите удвоенные числа.", "0", "sum += 2 * i"},
		{"even", "Только чётные", "Прибавьте только чётные числа.", "0", "if i%2 == 0 { sum += i }"},
		{"odd", "Только нечётные", "Прибавьте только нечётные числа.", "0", "if i%2 != 0 { sum += i }"},
		{"product", "Произведение", "Перемножьте все числа.", "1", "sum *= i"},
		{"count", "Кратные трём", "Подсчитайте количество чисел, кратных 3.", "0", "if i%3 == 0 { sum++ }"},
		{"power", "Степень двойки", "На каждом шаге удваивайте результат, начиная с 1.", "1", "sum *= 2"},
		{"subtract", "Обратный счёт", "Начните со 100 и вычтите каждое число.", "100", "sum -= i"},
		{"final", "Копилка", "В день i в копилку кладут i монет и ещё 2 монеты в чётные дни. Найдите общую сумму.", "0", "sum += i\n\tif i%2 == 0 { sum += 2 }"},
	}
	out := make([]Challenge, 0, len(specs))
	for i, s := range specs {
		bonus, period := 2, 2
		if s.id == "final" && v > 1 {
			bonus, period = replacementParameter(v), 2+v%3
			s.prompt = fmt.Sprintf("В день i в копилку кладут i монет. В дни, кратные %d, дополнительно кладут %d монет. Верните общий итог.", period, bonus)
			s.update = fmt.Sprintf("sum += i\nif i%%%d == 0 {sum += %d}", period, bonus)
		}
		goal := "Используйте for для чисел от 1 до n включительно. " + s.prompt + " При n = 0 верните начальное значение " + s.start + "."
		body := fmt.Sprintf("sum := %s\nfor i:=1;i<=n;i++ { %s }\nreturn sum", s.start, s.update)
		starter := fmt.Sprintf("sum := %s\nfor i:=1;i<=n;i++ {\n// Обновите sum.\n}\nreturn sum", s.start)
		if i == 1 {
			starter = strings.Replace(body, "i<=n", "i<n", 1)
		}
		inputs := []int{0, 1, 2, 3, 6, 12}
		if s.id == "count" || (s.id == "final" && period == 3) {
			inputs = []int{0, 2, 3, 4, 6, 12}
		} else if s.id == "final" && period == 4 {
			inputs = []int{0, 3, 4, 5, 8, 12}
		}
		task := numericVariant(numericTask{s.id, s.title, goal, body, func(x int) int { return loopAnswer(s.id, x, period, bonus) }}, v)
		q := solveTask(s.id, s.title, task.goal, "int", n, inputs, func(x int) string { return strconv.Itoa(task.answer(x)) })
		q.Kind = basicKind(i)
		q.Feedback = "Сверьте начальное значение и последнюю итерацию. В диапазон входит и n."
		q.Hints = [3]string{"Объявите накопитель до цикла.", "Если n равно нулю, тело цикла не выполняется.", boundaryHints["loops"][s.id]}
		q.retryHint(v)
		q.programs("", starter, task.body, "int")
		out = append(out, q)
	}
	return out
}

func loopAnswer(id string, n, period, bonus int) int {
	sum := n * (n + 1) / 2
	even := (n / 2) * (n/2 + 1)
	switch id {
	case "sum":
		return sum
	case "squares":
		return n * (n + 1) * (2*n + 1) / 6
	case "twice":
		return 2 * sum
	case "even":
		return even
	case "odd":
		return sum - even
	case "product":
		p := 1
		for i := 2; i <= n; i++ {
			p *= i
		}
		return p
	case "count":
		return n / 3
	case "power":
		return 1 << n
	case "subtract":
		return 100 - sum
	case "final":
		return sum + bonus*(n/period)
	}
	panic("missing loop reference")
}
