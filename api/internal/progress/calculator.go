package progress

import (
	"context"
	"encoding/json"
	"errors"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/lnked/study/api/internal/runner"
)

var ErrProjectSource = errors.New("invalid calculator files")

var starter = func() string {
	data, _ := json.Marshal(runner.Files{
		Calc: `package calc

import "errors"

func Calculate(a, b float64, op string) (float64, error) {
    // Обработайте четыре операции и деление на ноль.
    return 0, errors.New("invalid operation")
}
`,
		Parse: `package calc

import "errors"

func Parse(line string) (float64, string, float64, error) {
    // Разберите два числа и оператор. Проверьте формат строки.
    return 0, "", 0, errors.New("invalid input")
}
`,
	})
	return string(data)
}()

// Test inputs cross the worker boundary. Expected results stay in the API.
var cases = []struct{ title, input, want string }{
	{"Сложение", "2.5 + 3", "5.5"},
	{"Вычитание", "3 - 10", "-7"},
	{"Умножение", "-3 * 4", "-12"},
	{"Деление", "9 / 2", "4.5"},
	{"Деление на ноль", "7 / 0", "ERROR"},
	{"Неверное число", "abc + 1", "ERROR"},
	{"Неполное выражение", "1 +", "ERROR"},
	{"Неизвестный оператор", "2 ^ 3", "ERROR"},
}

func CalculatorInput() string {
	var b strings.Builder
	for _, c := range cases {
		b.WriteString(c.input)
		b.WriteByte('\n')
	}
	return b.String()
}

type Check struct {
	Title  string `json:"title"`
	Passed bool   `json:"passed"`
}

type Project struct {
	Source  string  `json:"source"`
	Version int64   `json:"version"`
	Passed  bool    `json:"passed"`
	Checks  []Check `json:"checks"`
	Main    string  `json:"main"`
	Mod     string  `json:"mod"`
	Starter string  `json:"starter"`
}

func (p Project) Files() (runner.Files, error) {
	var files runner.Files
	if len(p.Source) > runner.MaxSource || json.Unmarshal([]byte(p.Source), &files) != nil {
		return runner.Files{}, ErrProjectSource
	}
	return files, nil
}

func project(source string, version int64, passed bool, checks []bool) Project {
	p := Project{Source: source, Version: version, Passed: passed, Main: runner.CalculatorMain, Mod: runner.CalculatorMod, Starter: starter}
	for i, c := range cases {
		p.Checks = append(p.Checks, Check{c.title, i < len(checks) && checks[i]})
	}
	return p
}

func (s *Service) calculatorAccess(ctx context.Context, user int64) error {
	m, err := s.Map(ctx, user)
	if err != nil {
		return err
	}
	for _, module := range m.Modules {
		for _, stage := range module.Stages {
			if stage.Project && (stage.Status == "available" || stage.Status == "completed") {
				return nil
			}
		}
	}
	return ErrLocked
}

const readCalculator = "SELECT source,version,passed,checks FROM study_calculator WHERE account_id=$1"

func readProject(row pgx.Row) (Project, error) {
	var source string
	var version int64
	var passed bool
	var checks []bool
	if err := row.Scan(&source, &version, &passed, &checks); err != nil {
		return Project{}, err
	}
	return project(source, version, passed, checks), nil
}

func (s *Service) Calculator(ctx context.Context, user int64) (Project, error) {
	if err := s.calculatorAccess(ctx, user); err != nil {
		return Project{}, err
	}
	p, err := readProject(s.db.QueryRow(ctx, readCalculator, user))
	if errors.Is(err, pgx.ErrNoRows) {
		return project(starter, 0, false, nil), nil
	}
	return p, err
}

func (s *Service) withCalculator(ctx context.Context, user, version int64, apply func(pgx.Tx, Project) (Project, error)) (Project, error) {
	if err := s.calculatorAccess(ctx, user); err != nil {
		return Project{}, err
	}
	var result Project
	err := pgx.BeginFunc(ctx, s.db, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `INSERT INTO study_calculator(account_id,source) VALUES($1,$2)
 ON CONFLICT DO NOTHING`, user, starter); err != nil {
			return err
		}
		current, err := readProject(tx.QueryRow(ctx, readCalculator+" FOR UPDATE", user))
		if err != nil {
			return err
		}
		if current.Version != version {
			return ErrConflict
		}
		result, err = apply(tx, current)
		return err
	})
	return result, err
}

func (s *Service) SaveCalculator(ctx context.Context, user, version int64, source string) (Project, error) {
	if _, err := (Project{Source: source}).Files(); err != nil {
		return Project{}, err
	}
	return s.withCalculator(ctx, user, version, func(tx pgx.Tx, current Project) (Project, error) {
		return readProject(tx.QueryRow(ctx, `UPDATE study_calculator SET source=$2,version=version+1,
 checks=CASE WHEN source=$2 THEN checks ELSE '{}' END WHERE account_id=$1
 RETURNING source,version,passed,checks`, user, source))
	})
}

func grade(result runner.Result) []bool {
	checks := make([]bool, len(cases))
	if result.Status != "ok" {
		return checks
	}
	lines := strings.Split(strings.TrimSuffix(result.Output, "\n"), "\n")
	if len(lines) != len(cases) {
		return checks
	}
	for i, c := range cases {
		checks[i] = lines[i] == c.want
	}
	return checks
}

func (s *Service) FinishCalculator(ctx context.Context, user, version int64, result runner.Result, submit bool) (Project, error) {
	return s.withCalculator(ctx, user, version, func(tx pgx.Tx, current Project) (Project, error) {
		if !submit {
			return current, nil
		}
		checks := grade(result)
		if !current.Passed && ProjectPassed(checks) {
			if err := earn(ctx, tx, user, "calculator"); err != nil {
				return Project{}, err
			}
		}
		return readProject(tx.QueryRow(ctx, `UPDATE study_calculator SET checks=$2,passed=passed OR $3 WHERE account_id=$1
 RETURNING source,version,passed,checks`, user, checks, ProjectPassed(checks)))
	})
}
