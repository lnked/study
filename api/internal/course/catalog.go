package course

func Catalog() Course {
	catalog := Course{Version: "1.9.0", Modules: []Module{
		{ID: "basics", Title: "Основы", Stages: []Stage{
			{ID: "intro", Title: "Знакомство с Go", Lessons: []Lesson{
				{ID: "print-line", Title: "Первая строка", Text: "Выполнение начинается с функции main. Вызов fmt.Println выводит строку и добавляет перенос строки.",
					Walkthrough: firstLine(),
				},
				{ID: "print-order", Walkthrough: printOrder(), Title: "Порядок вывода", Text: "Внутри main команды выполняются сверху вниз. Если сначала вызвать fmt.Println(1), а затем fmt.Println(2), в консоли появится 1, а на следующей строке — 2. Чтобы поменять строки местами, переставьте вызовы."},
			}},
			{ID: "types", Title: "Переменные и типы данных", Lessons: []Lesson{
				{ID: "declare", Title: "Короткое объявление", Text: "Внутри функции запись n := 5 создаёт переменную n типа int и присваивает ей значение 5.",
					Walkthrough: declare(),
				},
			}},
			{ID: "conditions", Title: "Условия", Lessons: []Lesson{{ID: "compare", Title: "Сравнение чисел", Text: "Конструкция if выбирает, какой блок кода выполнить. Если условие истинно, Go выполняет первый блок. Иначе выполняется блок else.", Walkthrough: compare()}}},
			{ID: "loops", Title: "Циклы", Lessons: []Lesson{{ID: "loop-sum", Title: "Сумма в цикле", Text: "Цикл for повторяет блок кода, пока условие истинно. Сложим числа от 1 до 3. Счётчик i растёт после каждого прохода, а sum хранит накопленную сумму.", Walkthrough: loopSum()}}},
			{ID: "functions", Title: "Функции", Lessons: []Lesson{
				{ID: "double-value", Title: "Аргументы и результат", Text: "Функция объединяет действия под одним именем. В записи func double(n int) int первый int задаёт тип параметра n, второй — тип результата. При вызове double(6) параметр получает значение 6. Команда return завершает вызов и передаёт результат обратно в main.", Walkthrough: doubleValue()},
				{ID: "safe-division", Title: "Как вернуть ошибку", Text: "Функция может вернуть сразу два значения. В калькуляторе это результат и ошибка. Если делитель равен нулю, функция вернёт ошибку до деления. В остальных случаях второе значение равно nil. Проверьте err до использования результата.", Walkthrough: safeDivision()},
			}},
			{ID: "calculator", Title: "Проект «Калькулятор»"},
		}},
		{ID: "collections", Title: "Структуры данных", Stages: []Stage{
			{ID: "arrays", Title: "Массивы"},
			{ID: "slices", Title: "Слайсы"},
			{ID: "maps", Title: "Словари map"},
			{ID: "strings", Title: "Строки"},
			{ID: "pointers", Title: "Указатели"},
			{ID: "contacts", Title: "Проект «Контакты»"},
		}},
		{ID: "abstractions", Title: "Устройство программ", Stages: []Stage{
			{ID: "structs", Title: "Структуры"},
			{ID: "methods", Title: "Методы"},
			{ID: "interfaces", Title: "Интерфейсы"},
			{ID: "errors", Title: "Обработка ошибок"},
			{ID: "packages", Title: "Пакеты"},
			{ID: "generics", Title: "Обобщения"},
		}},
		{ID: "data", Title: "Работа с данными", Stages: []Stage{
			{ID: "files", Title: "Файлы"},
			{ID: "json", Title: "JSON"},
			{ID: "time", Title: "Дата и время"},
			{ID: "expenses", Title: "Проект «Трекер расходов»"},
		}},
		{ID: "concurrency", Title: "Конкурентность", Stages: []Stage{
			{ID: "goroutines", Title: "Горутины"},
			{ID: "channels", Title: "Каналы"},
			{ID: "sync", Title: "Синхронизация"},
			{ID: "context", Title: "Управление отменой через context"},
			{ID: "downloader", Title: "Проект «Загрузчик»"},
		}},
		{ID: "services", Title: "Backend", Stages: []Stage{
			{ID: "http", Title: "HTTP"},
			{ID: "rest", Title: "REST API"},
			{ID: "sql", Title: "Базы данных и SQL"},
			{ID: "auth", Title: "Авторизация"},
			{ID: "middleware", Title: "Middleware"},
		}},
		{ID: "release", Title: "Выпускной проект", Stages: []Stage{
			{ID: "testing", Title: "Тестирование"},
			{ID: "docker", Title: "Docker"},
			{ID: "backend", Title: "Итоговый проект «API объявлений»"},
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
