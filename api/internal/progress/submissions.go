package progress

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

// Never store runner output, test inputs, hints or reference answers.
type Submission struct {
	ID        int64     `json:"id"`
	LessonID  string    `json:"lessonId"`
	StageID   string    `json:"stageId"`
	TaskID    string    `json:"taskId"`
	Variant   int       `json:"variant"`
	Version   string    `json:"version"`
	Source    string    `json:"source"`
	Status    string    `json:"status"`
	Correct   bool      `json:"correct"`
	CreatedAt time.Time `json:"createdAt"`
}

type Attempts struct {
	Attempts []Submission `json:"attempts"`
	More     bool         `json:"more"`
}

type executor interface {
	Exec(context.Context, string, ...any) (pgconn.CommandTag, error)
}

func saveAttempt(ctx context.Context, db executor, user int64, a Submission) error {
	_, err := db.Exec(ctx, `INSERT INTO study_attempts(account_id,lesson_id,stage_id,task_id,variant,version,source,status,correct)
 VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9)`, user, a.LessonID, a.StageID, a.TaskID, a.Variant, a.Version, []byte(a.Source), a.Status, a.Correct)
	return err
}

func (s *Service) RecordCheck(ctx context.Context, user int64, id, source, status string, correct bool) error {
	return saveAttempt(ctx, s.db, user, Submission{LessonID: id, Version: s.catalog.Version, Source: source, Status: status, Correct: correct})
}

func (s *Service) History(ctx context.Context, user, before int64) (Attempts, error) {
	const size = 30
	if before < 0 {
		return Attempts{}, ErrAttempt
	}
	rows, err := s.db.Query(ctx, `SELECT id,lesson_id,stage_id,task_id,variant,version,source,status,correct,created_at
 FROM study_attempts WHERE account_id=$1 AND ($2::bigint=0 OR id<$2) ORDER BY id DESC LIMIT $3`, user, before, size+1)
	if err != nil {
		return Attempts{}, err
	}
	items, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (Submission, error) {
		var item Submission
		var raw []byte
		err := row.Scan(&item.ID, &item.LessonID, &item.StageID, &item.TaskID, &item.Variant, &item.Version, &raw, &item.Status, &item.Correct, &item.CreatedAt)
		item.Source = string(raw)
		return item, err
	})
	if err != nil {
		return Attempts{}, err
	}
	return Attempts{Attempts: items[:min(size, len(items))], More: len(items) > size}, nil
}

func earn(ctx context.Context, tx pgx.Tx, user int64, stage string) error {
	_, err := tx.Exec(ctx, `INSERT INTO study_skills(account_id,stage_id) VALUES($1,$2) ON CONFLICT DO NOTHING`, user, stage)
	return err
}
