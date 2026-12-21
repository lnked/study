package progress

import (
	"context"
	"errors"
	"github.com/jackc/pgx/v5"
	"github.com/lnked/study/api/internal/runner"
	"strings"
)

type TestCase struct {
	Input    string `json:"input"`
	Expected string `json:"expected"`
}
type Exercise struct {
	Title     string     `json:"title"`
	Prompt    string     `json:"prompt"`
	Starter   string     `json:"starter"`
	Reference string     `json:"reference"`
	Cases     []TestCase `json:"cases"`
}
type PublicExercise struct {
	Title   string `json:"title"`
	Prompt  string `json:"prompt"`
	Starter string `json:"starter"`
	Tests   int    `json:"tests"`
}

func publicExercises(all []Exercise) []PublicExercise {
	result := make([]PublicExercise, len(all))
	for i, x := range all {
		result[i] = PublicExercise{x.Title, x.Prompt, x.Starter, len(x.Cases)}
	}
	return result
}
func (m Material) ValidateExercises(publish bool) error {
	if len(m.Exercises) > 6 {
		return ErrAttempt
	}
	for _, x := range m.Exercises {
		if len(x.Title) > 200 || len(x.Prompt) > 3000 || len(x.Starter) > runner.MaxSource || len(x.Reference) > runner.MaxSource || len(x.Cases) > 6 || strings.ContainsRune(x.Title+x.Prompt+x.Starter+x.Reference, 0) {
			return ErrAttempt
		}
		if publish && (strings.TrimSpace(x.Title) == "" || strings.TrimSpace(x.Prompt) == "" || strings.TrimSpace(x.Reference) == "" || len(x.Cases) == 0) {
			return ErrAttempt
		}
		for _, c := range x.Cases {
			if len(c.Input) > runner.MaxInput || len(c.Expected) > runner.MaxOutput || strings.ContainsRune(c.Input+c.Expected, 0) {
				return ErrAttempt
			}
		}
	}
	return nil
}
func (s *Service) published(ctx context.Context, user int64, id, locale string) (Material, int64, error) {
	if _, e := s.Read(ctx, user, id); e != nil {
		return Material{}, 0, e
	}
	var m Material
	var rev int64
	e := s.db.QueryRow(ctx, "SELECT revision,content FROM study_editions WHERE lesson_id=$1 AND locale=$2 AND published ORDER BY revision DESC LIMIT 1", id, locale).Scan(&rev, &m)
	if errors.Is(e, pgx.ErrNoRows) {
		return Material{}, 0, nil
	}
	return m, rev, e
}
func (s *Service) Exercise(ctx context.Context, user int64, id, locale string, revision int64, index int) (Exercise, error) {
	m, current, e := s.published(ctx, user, id, locale)
	if e != nil {
		return Exercise{}, e
	}
	if revision != current {
		return Exercise{}, ErrConflict
	}
	if index < 0 || index >= len(m.Exercises) {
		return Exercise{}, ErrUnknown
	}
	return m.Exercises[index], nil
}
