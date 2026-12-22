package course

type ExamQuestion struct {
	Prompt  string    `json:"prompt"`
	Choices [3]string `json:"choices"`
	correct int
	topic   ReviewTopic
}

type ReviewTopic struct {
	Lesson string `json:"lesson"`
	Skill  string `json:"skill"`
}

func Exam(alternate bool) []ExamQuestion {
	if alternate {
		return []ExamQuestion{
			{"var n int\nfmt.Println(n + 3)", [3]string{"0", "nil", "3"}, 2, ReviewTopic{"declare", "Начальное значение целого числа"}},
			{"a := []int{1, 2, 3}\nfmt.Println(len(a[1:1]))", [3]string{"1", "0", "2"}, 1, ReviewTopic{"slices-lab", "Границы среза"}},
			{"m := map[string]int{\"a\": 0}\nv, ok := m[\"a\"]\nfmt.Println(v, ok)", [3]string{"0 true", "0 false", "1 true"}, 0, ReviewTopic{"maps-lab", "Проверка наличия ключа"}},
			{"e := errors.New(\"file\")\nerr := fmt.Errorf(\"read: %v\", e)\nfmt.Println(errors.Is(err, e))", [3]string{"true", "nil", "false"}, 2, ReviewTopic{"errors-lab", "Сохранение причины ошибки"}},
			{"func main() {\n    defer fmt.Print(2)\n    fmt.Print(1)\n    return\n}", [3]string{"21", "12", "1"}, 1, ReviewTopic{"files-lab", "Отложенный вызов"}},
			{"var ch chan int\nselect {\ncase <-ch: fmt.Print(1)\ndefault: fmt.Print(2)\n}", [3]string{"2", "1", "0"}, 0, ReviewTopic{"context-lab", "Отключение ветки select"}},
			{"На счёте было 100. В транзакции списали 30, затем успешно выполнили Rollback. Сколько осталось?", [3]string{"70", "30", "100"}, 2, ReviewTopic{"sql-lab", "Откат транзакции"}},
		}
	}

	return []ExamQuestion{
		{"Какое значение у var n int до присваивания?", [3]string{"nil", "0", "1"}, 1, ReviewTopic{"declare", "Начальное значение целого числа"}},
		{"Что вернёт len([]int{2, 4, 6}[1:])?", [3]string{"2", "3", "4"}, 0, ReviewTopic{"slices-lab", "Границы среза"}},
		{"Что означает ok в v, ok := m[key]?", [3]string{"v не равно нулю", "map заполнена", "Ключ найден"}, 2, ReviewTopic{"maps-lab", "Проверка наличия ключа"}},
		{"Как сохранить исходную ошибку в fmt.Errorf?", [3]string{"%v", "%w", "%s"}, 1, ReviewTopic{"errors-lab", "Сохранение причины ошибки"}},
		{"Когда выполнится defer f()?", [3]string{"При выходе из функции", "В новой горутине", "До следующей строки"}, 0, ReviewTopic{"files-lab", "Отложенный вызов"}},
		{"Как отключить ветку с чтением из канала в select?", [3]string{"Закрыть канал", "Прочитать всё", "Присвоить каналу nil"}, 2, ReviewTopic{"context-lab", "Отключение ветки select"}},
		{"Что делать при ошибке внутри транзакции до Commit?", [3]string{"Повторить Commit", "Откатить транзакцию", "Закрыть пул"}, 1, ReviewTopic{"sql-lab", "Откат транзакции"}},
	}
}

// ReviewExam returns only the topics to revisit. Answers and choice indices
// are private, including on an incomplete submission.
func ReviewExam(answers []*int, alternate bool) ([]ReviewTopic, bool) {
	questions := Exam(alternate)
	if len(questions) != len(answers) {
		return nil, false
	}
	var review []ReviewTopic
	for i, q := range questions {
		if answers[i] == nil || *answers[i] < 0 || *answers[i] >= len(q.Choices) {
			return nil, false
		}
		if *answers[i] != q.correct {
			review = append(review, q.topic)
		}
	}
	return review, len(review) == 0
}
