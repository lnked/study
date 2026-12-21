package progress

import (
	"context"
	"github.com/jackc/pgx/v5"
	"slices"
	"strings"
)

type Material struct {
	Exercises   []Exercise `json:"exercises,omitempty"`
	Text        string     `json:"text"`
	Question    string     `json:"question"`
	Answer      string     `json:"answer"`
	Explanation string     `json:"explanation"`
}
type Edition struct {
	Revision  int64    `json:"revision"`
	Published bool     `json:"published"`
	Material  Material `json:"material"`
}

func (s *Service) Studio(ctx context.Context, id, locale string, edit *Edition) (any, error) {
	if !slices.Contains([]string{"ru", "en", "es", "pt-BR", "fr", "de", "zh-CN"}, locale) {
		return nil, ErrAttempt
	}
	known := false
	var lessons []Summary
	var original string
	for _, m := range s.catalog.Modules {
		for _, stage := range m.Stages {
			for _, l := range stage.Lessons {
				lessons = append(lessons, Summary{ID: l.ID, Title: l.Title})
				if l.ID == id {
					original = l.Text
					known = true
				}
			}
		}
	}
	if id == "" && edit == nil {
		return lessons, nil
	}
	if !known {
		return nil, ErrUnknown
	}
	if edit != nil {
		m := edit.Material
		if err := m.ValidateExercises(edit.Published); err != nil {
			return nil, err
		}
		m.Answer = strings.ReplaceAll(strings.ReplaceAll(m.Answer, "\r\n", "\n"), "\r", "\n")
		if edit.Revision < 0 || len(m.Text) > 16000 || len(m.Question) > 1000 || len(m.Answer) > 500 || len(m.Explanation) > 2000 || strings.ContainsRune(m.Text+m.Question+m.Answer+m.Explanation, 0) || (strings.TrimSpace(m.Question) == "") != (strings.TrimSpace(m.Answer) == "") {
			return nil, ErrAttempt
		}
		tag, e := s.db.Exec(ctx, `INSERT INTO study_editions(lesson_id,locale,revision,content,published)
  SELECT $1,$2,$3::bigint+1,$4,$5 WHERE $3=(SELECT coalesce(max(revision),0) FROM study_editions WHERE lesson_id=$1 AND locale=$2) ON CONFLICT DO NOTHING`, id, locale, edit.Revision, m, edit.Published)
		if e != nil {
			return nil, e
		}
		if tag.RowsAffected() != 1 {
			return nil, ErrConflict
		}
	}
	rows, e := s.db.Query(ctx, "SELECT revision,published,content FROM study_editions WHERE lesson_id=$1 AND locale=$2 ORDER BY revision DESC LIMIT 20", id, locale)
	if e != nil {
		return nil, e
	}
	versions, e := pgx.CollectRows(rows, pgx.RowToStructByPos[Edition])
	if e != nil {
		return nil, e
	}
	rows, e = s.db.Query(ctx, "SELECT stage_id, task_id, count(*), count(*) FILTER(WHERE correct) FROM study_attempts WHERE stage_id!='' GROUP BY 1,2 ORDER BY count(*) FILTER(WHERE NOT correct) DESC,1,2")
	if e != nil {
		return nil, e
	}
	scores, e := pgx.CollectRows(rows, pgx.RowToStructByPos[Score])
	return map[string]any{"original": original, "versions": versions, "scores": scores}, e
}
func (s *Service) Supplement(ctx context.Context, user int64, id, locale, answer string, revision int64) (any, error) {
	m, rev, e := s.published(ctx, user, id, locale)
	if e != nil {
		return nil, e
	}
	if rev == 0 {
		return struct{}{}, nil
	}
	out := map[string]any{"exercises": publicExercises(m.Exercises), "text": m.Text, "question": m.Question, "revision": rev}
	if answer != "" {
		if revision != rev {
			return nil, ErrConflict
		}
		out["correct"] = strings.TrimSpace(m.Answer) == strings.TrimSpace(answer) && strings.TrimSpace(answer) != ""
		out["explanation"] = m.Explanation
	}
	return out, nil
}
