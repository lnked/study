package course

import "fmt"

const blankProgram = "package main\n\nimport \"fmt\"\n\nfunc main() {\n\tfmt.Println()\n}\n"

// Starters are authored separately from the reference answers. A broken or
// incomplete program is public, even before a learner asks for a hint.
func preparePrinting(q *Challenge, index, variant int) {
	q.Kind = "Написать программу"
	q.Starter = blankProgram
	if q.Control {
		q.Kind = "Контрольная"
	}
	n := variant
	var repair, complete, repairTip, completeTip string
	q.Feedback = "Каждый Println добавляет один перенос строки. Внутри текста учитываются регистр, пробелы и знаки препинания."
	repair = fmt.Sprintf("fmt.Println(\"Путь %d\")\n\tfmt.Println(\"Лесная\")", n)
	repairTip = "Вызовы выполняются сверху вниз. Сначала должно появиться название станции."
	complete = fmt.Sprintf("fmt.Print(\"Книга %d \")\n\t// Добавьте название в двойных кавычках и перевод строки.", n)
	completeTip = "Кавычки внутри строки нужно экранировать. Print не переводит строку, Println переводит."
	var body string
	switch index {
	case 1:
		q.Kind = "Исправить ошибку"
		body = repair
		q.Feedback = repairTip
	case 2:
		q.Kind = "Дополнить код"
		body = complete
		q.Feedback = completeTip
	default:
		return
	}
	q.Starter = "package main\n\nimport \"fmt\"\n\nfunc main() {\n\t" + body + "\n}\n"
}
