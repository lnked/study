// Package workbench describes the fixed entry points of optional course projects.
// Only the two editable Go files and stdin come from the browser.
package workbench

import (
	"maps"
	"slices"
	"strings"
)

func RequiredProjects() []string { return slices.Sorted(maps.Keys(projects)) }

type Project struct {
	Title           string   `json:"title"`
	Steps           []string `json:"steps"`
	Main            string   `json:"main"`
	Model           string   `json:"model"`
	Logic           string   `json:"logic"`
	Example         string   `json:"example"`
	Output          string   `json:"output"`
	input, expected string
}

func (p Project) Cases() (string, string) { return p.input, p.expected }

const scanner = `package main
import ("bufio"; "fmt"; "os")
func main(){
 scan:=bufio.NewScanner(os.Stdin)
 for scan.Scan(){fmt.Println(Handle(scan.Text()))}
}
`
const httpMain = `package main
import ("bufio";"fmt";"os";"strings";"net/http/httptest")
func main(){
 scan:=bufio.NewScanner(os.Stdin)
 for scan.Scan(){
  parts:=strings.SplitN(scan.Text()," ",3)
  if len(parts)<2 {fmt.Println("ERROR"); continue}
  body:=""
  if len(parts)==3 {body=parts[2]}
  r:=httptest.NewRequest(parts[0],"/ads",strings.NewReader(body))
  if parts[1]!="-" {r.Header.Set("Authorization",parts[1])}
  w:=httptest.NewRecorder()
  Handle(w,r)
  fmt.Println(w.Code,strings.TrimSpace(w.Body.String()))
 }
}
`

func Find(id string) (Project, bool) {
	p, ok := projects[id]
	if ok && p.Main == "" {
		p.Main = scanner
	}
	return p, ok
}
func (p Project) Results(out string) []bool {
	want := strings.Split(strings.TrimSuffix(p.expected, "\n"), "\n")
	got := strings.Split(strings.TrimSuffix(out, "\n"), "\n")
	ok := make([]bool, len(want))
	for i, line := range want {
		ok[i] = i < len(got) && got[i] == line
	}
	if len(got) != len(want) || !strings.HasSuffix(out, "\n") {
		ok[len(ok)-1] = false
	}
	return ok
}

var projects = map[string]Project{
	"contacts": {Title: "Книга контактов", Steps: []string{
		"В model.go создайте словарь имён и телефонов. Введите PUT имя номер, чтобы добавить или заменить телефон. Ответ OK.",
		"В logic.go разберите команды через strings.Fields. GET имя возвращает номер или NONE. DEL имя удаляет запись и возвращает OK, если она была, иначе NONE.",
		"При неверной команде или числе аргументов верните ERROR. Сохраняйте данные между строками одного запуска."},
		Model: `package main

// Добавьте поле со словарём и инициализируйте его.
type Book struct{}
var book = Book{}
`, Logic: `package main

func Handle(line string) string {
 // Разберите одну команду и обратитесь к book.
 return "ERROR"
}
`, Example: "PUT Лена 007\nGET Лена\nDEL Лена\nGET Лена\n", Output: "OK\n007\nOK\nNONE\n",
		input: "GET Max\nPUT Max 012\nPUT Max 101\nPUT Ира 22\nGET Max\nDEL Max\nDEL Max\nGET Ира\nPUT O\nX\n", expected: "NONE\nOK\nOK\nOK\n101\nOK\nNONE\n22\nERROR\nERROR\n"},
	"expenses": {Title: "Трекер расходов", Steps: []string{
		"Опишите Expense с полями group (строка) и amount (целое). Каждая строка ввода — отдельный JSON-массив расходов.",
		"Декодируйте строку. Верните ERROR при неверном JSON, пустой категории, отрицательной сумме или null.",
		"Сложите суммы по категориям и верните компактный JSON-объект через json.Marshal. Пустой массив даёт {}."},
		Model: `package main

type Expense struct {
 // Опишите поля и теги JSON.
}
`, Logic: `package main

func Handle(line string) string {
 // json.Unmarshal → группировка → json.Marshal
 return "ERROR"
}
`, Example: `[{"group":"еда","amount":7},{"group":"еда","amount":2}]
[]
`, Output: "{\"еда\":9}\n{}\n", input: `[]
[{"group":"b","amount":2},{"group":"a","amount":5},{"group":"b","amount":1}]
null
[{"group":"x","amount":-2}]
[{"group":"","amount":4}]
!
`, expected: "{}\n{\"a\":5,\"b\":3}\nERROR\nERROR\nERROR\nERROR\n"},
	"downloader": {Title: "Конкурентный загрузчик", Steps: []string{
		"Вместо сети используйте Fetch из model.go. Каждая строка содержит имена файлов через пробел. Любое имя, кроме missing, даёт строку data:имя.",
		"При пяти файлах загружайте одновременно от двух до трёх файлов. Запустите их через go, передайте индексы через канал. Сохраните исходный порядок и соедините результаты запятой.",
		"При ошибке верните ERROR без частичного ответа. Дождитесь всех работников. Для пустого ввода верните пустую строку. Реальный HTTP и отмена по контексту разбираются в labs/download.go."},
		Model: `package main
import "errors"

func Fetch(name string)(string,error){
 // Реализуйте локальный источник данных.
 return "",errors.New("missing")
}
`, Logic: `package main

func Handle(line string) string {
 // Распределите задания между работниками.
 return "ERROR"
}
`, Example: "a b c\nmissing\n", Output: "data:a,data:b,data:c\nERROR\n", input: "a\nx y x z q\nb c d e f\na missing b\n\nтест\n", expected: "data:a\ndata:x,data:y,data:x,data:z,data:q\ndata:b,data:c,data:d,data:e,data:f\nERROR\n\ndata:тест\n"},
	"rest": {Title: "REST API каталога", Main: httpMain, Steps: []string{
		"Опишите хранилище названий. В каждой строке заданы метод, символ - и тело. main.go вызывает обработчик через httptest без сетевых соединений.",
		"GET /ads возвращает JSON-массив названий по порядку добавления, изначально []. POST /ads принимает обычный текст, обрезает пробелы, добавляет название и возвращает 201 и OK.",
		"Пустое название даёт 400 и ERROR, любой другой метод — 405 и ERROR. Для практики с PostgreSQL перейдите к labs/README.md."},
		Model: store, Logic: handler, Example: "GET -\nPOST - Стол\nGET -\n", Output: "200 []\n201 OK\n200 [\"Стол\"]\n",
		input: "GET -\nPOST - Chair\nPOST -\nPOST - Red lamp\nGET -\nPUT -\n", expected: "200 []\n201 OK\n400 ERROR\n201 OK\n200 [\"Chair\",\"Red lamp\"]\n405 ERROR\n"},
	"backend": {Title: "Доска объявлений", Main: httpMain, Steps: []string{
		"Строка запроса содержит метод, учебный токен и текст. Все запросы идут на /ads через httptest. GET доступен всем и возвращает JSON-массив названий, изначально [].",
		"Остальные запросы требуют заголовок Authorization со значением demo. Иначе верните 401 и ERROR. POST добавляет непустое название без пробелов по краям и возвращает 201 и OK. Пустое название даёт 400 и ERROR.",
		"DELETE удаляет последнее объявление и возвращает 200 и OK, для пустого списка — 404 и ERROR. Неизвестный метод с токеном даёт 405 и ERROR. Затем пройдите приёмку полноценного API в labs/README.md."},
		Model: store, Logic: handler, Example: "POST - Стул\nPOST demo Стул\nGET -\n", Output: "401 ERROR\n201 OK\n200 [\"Стул\"]\n",
		input: "GET -\nPOST invalid Car\nPOST demo\nPOST demo Car\nPOST demo Desk\nDELETE -\nGET -\nDELETE demo\nGET -\nDELETE demo\nDELETE demo\nPUT demo\n", expected: "200 []\n401 ERROR\n400 ERROR\n201 OK\n201 OK\n401 ERROR\n200 [\"Car\",\"Desk\"]\n200 OK\n200 [\"Car\"]\n200 OK\n404 ERROR\n405 ERROR\n"},
}

const store = `package main

// Храните объявления до конца запуска.
type Store struct{}
var ads Store
`
const handler = `package main
import "net/http"

func Handle(w http.ResponseWriter,r *http.Request) {
 // Обработайте метод, заголовки и тело запроса.
 http.Error(w,"ERROR",http.StatusNotImplemented)
}
`
