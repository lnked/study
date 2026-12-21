package course

func Catalog() Course {
	catalog := Course{Version: "1.8.0", Modules: []Module{
		{ID: "basics", Title: "Основы", Stages: []Stage{
			{ID: "intro", Title: "Знакомство с Go", Lessons: []Lesson{
				{ID: "print-line", Title: "Первая строка", Text: "Выполнение начинается с функции main. Вызов fmt.Println выводит строку и добавляет перенос строки.",
					Walkthrough: firstLine(),
					Tasks: []Task{{ID: "greeting", Title: "Приветствие", Variants: []Variant{
						{ID: "hello-go", Prompt: "Выведите Привет, Go! с переносом строки.", Answer: `fmt.Println("Привет, Go!")`, HiddenTests: []string{"Привет, Go!\n"}},
						{ID: "hello-world", Prompt: "Выведите Привет, мир! с переносом строки.", Answer: `fmt.Println("Привет, мир!")`, HiddenTests: []string{"Привет, мир!\n"}},
					}}},
				},
				{ID: "print-order", Walkthrough: printOrder(), Title: "Порядок вывода", Text: "Внутри main команды выполняются сверху вниз. Если сначала вызвать fmt.Println(1), а затем fmt.Println(2), в консоли появится 1, а на следующей строке — 2. Чтобы поменять строки местами, переставьте вызовы."},
			}},
			{ID: "types", Title: "Переменные и типы данных", Requires: "intro", Lessons: []Lesson{
				{ID: "declare", Title: "Короткое объявление", Text: "Внутри функции запись n := 5 создаёт переменную n типа int и присваивает ей значение 5.",
					Walkthrough: declare(),
					Tasks: []Task{{ID: "print-number", Title: "Вывод числа", Variants: []Variant{
						{ID: "five", Prompt: "Объявите n со значением 5 и выведите его.", Answer: "n := 5\nfmt.Println(n)", HiddenTests: []string{"5\n"}},
						{ID: "eight", Prompt: "Объявите n со значением 8 и выведите его.", Answer: "n := 8\nfmt.Println(n)", HiddenTests: []string{"8\n"}},
					}}},
				},
			}},
			{ID: "conditions", Title: "Условия", Requires: "types", Lessons: []Lesson{{ID: "compare", Title: "Сравнение чисел", Text: "Конструкция if выбирает, какой блок кода выполнить. Если условие истинно, Go выполняет первый блок. Иначе выполняется блок else.", Walkthrough: compare()}}},
			{ID: "loops", Title: "Циклы", Requires: "conditions", Lessons: []Lesson{{ID: "loop-sum", Title: "Сумма в цикле", Text: "Цикл for повторяет блок кода, пока условие истинно. Сложим числа от 1 до 3. Счётчик i растёт после каждого прохода, а sum хранит накопленную сумму.", Walkthrough: loopSum()}}},
			{ID: "functions", Title: "Функции", Requires: "loops", Lessons: []Lesson{
				{ID: "double-value", Title: "Аргументы и результат", Text: "Функция объединяет действия под одним именем. В записи func double(n int) int первый int задаёт тип параметра n, второй — тип результата. При вызове double(6) параметр получает значение 6. Команда return завершает вызов и передаёт результат обратно в main.", Walkthrough: doubleValue()},
				{ID: "safe-division", Title: "Как вернуть ошибку", Text: "Функция может вернуть сразу два значения. В калькуляторе это результат и ошибка. Если делитель равен нулю, функция вернёт ошибку до деления. В остальных случаях второе значение равно nil. Проверьте err до использования результата.", Walkthrough: safeDivision()},
			}},
			{ID: "calculator", Title: "Проект «Калькулятор»", Requires: "functions"},
		}},
		{ID: "collections", Title: "Структуры данных", Stages: []Stage{
			{ID: "arrays", Title: "Массивы", Requires: "calculator"},
			{ID: "slices", Title: "Слайсы", Requires: "arrays"},
			{ID: "maps", Title: "Словари map", Requires: "slices"},
			{ID: "strings", Title: "Строки", Requires: "maps"},
			{ID: "pointers", Title: "Указатели", Requires: "strings"},
			{ID: "contacts", Title: "Проект «Контакты»", Requires: "pointers"},
		}},
		{ID: "abstractions", Title: "Устройство программ", Stages: []Stage{
			{ID: "structs", Title: "Структуры", Requires: "contacts"},
			{ID: "methods", Title: "Методы", Requires: "structs"},
			{ID: "interfaces", Title: "Интерфейсы", Requires: "methods"},
			{ID: "errors", Title: "Обработка ошибок", Requires: "interfaces"},
			{ID: "packages", Title: "Пакеты", Requires: "errors"},
			{ID: "generics", Title: "Обобщения", Requires: "packages"},
		}},
		{ID: "data", Title: "Работа с данными", Stages: []Stage{
			{ID: "files", Title: "Файлы", Requires: "generics"},
			{ID: "json", Title: "JSON", Requires: "files"},
			{ID: "time", Title: "Дата и время", Requires: "json"},
			{ID: "expenses", Title: "Проект «Трекер расходов»", Requires: "time"},
		}},
		{ID: "concurrency", Title: "Конкурентность", Stages: []Stage{
			{ID: "goroutines", Title: "Горутины", Requires: "expenses"},
			{ID: "channels", Title: "Каналы", Requires: "goroutines"},
			{ID: "sync", Title: "Синхронизация", Requires: "channels"},
			{ID: "context", Title: "Управление отменой через context", Requires: "sync"},
			{ID: "downloader", Title: "Проект «Загрузчик»", Requires: "context"},
		}},
		{ID: "services", Title: "Backend", Stages: []Stage{
			{ID: "http", Title: "HTTP", Requires: "downloader"},
			{ID: "rest", Title: "REST API", Requires: "http"},
			{ID: "sql", Title: "Базы данных и SQL", Requires: "rest"},
			{ID: "auth", Title: "Авторизация", Requires: "sql"},
			{ID: "middleware", Title: "Middleware", Requires: "auth"},
		}},
		{ID: "release", Title: "Выпускной проект", Stages: []Stage{
			{ID: "testing", Title: "Тестирование", Requires: "middleware"},
			{ID: "docker", Title: "Docker", Requires: "testing"},
			{ID: "backend", Title: "Итоговый проект «API объявлений»", Requires: "docker"},
		}},
	}}

	for _, m := range catalog.Modules {
		for i, s := range m.Stages {
			if w, ok := workshops[s.ID]; ok {
				m.Stages[i].Lessons = []Lesson{w.lesson(s.ID)}
			}
			for j := range m.Stages[i].Lessons {
				l := &m.Stages[i].Lessons[j]
				l.Walkthrough.ReadingNotes = readingNotes[l.ID]
				l.Walkthrough.Guide = guides[l.ID]
				l.Walkthrough.Guide.TraceText = traceTranslations(l.ID, l.Walkthrough.Steps)
			}
		}
	}
	return catalog
}
