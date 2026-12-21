package httpapi

import "slices"

type question struct {
	Prompt  string    `json:"prompt"`
	Choices [3]string `json:"choices"`
	correct int
}

var exam = []question{
	{"Какое значение у var n int до присваивания?", [3]string{"nil", "0", "1"}, 1},
	{"Что вернёт len([]int{2, 4, 6}[1:])?", [3]string{"2", "3", "4"}, 0},
	{"Что означает ok в v, ok := m[key]?", [3]string{"v не равно нулю", "map заполнена", "Ключ найден"}, 2},
	{"Как сохранить исходную ошибку в fmt.Errorf?", [3]string{"%v", "%w", "%s"}, 1},
	{"Когда выполнится defer f()?", [3]string{"При выходе из функции", "В новой горутине", "До следующей строки"}, 0},
	{"Как отключить ветку с чтением из канала в select?", [3]string{"Закрыть канал", "Прочитать всё", "Присвоить каналу nil"}, 2},
	{"Что делать при ошибке внутри транзакции до Commit?", [3]string{"Повторить Commit", "Откатить транзакцию", "Закрыть пул"}, 1},
}

func passed(answers []*int) bool {
	if len(answers) != len(exam) {
		return false
	}
	return slices.EqualFunc(answers, exam, func(a *int, q question) bool { return a != nil && q.correct == *a })
}
