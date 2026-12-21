package progress

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
)

type Draft struct {
	Source  string `json:"source"`
	Version int64  `json:"version"`
}

var ErrConflict = errors.New("draft version conflict")

func (s *Service) Draft(ctx context.Context, user int64, id string) (Draft, error) {
	if _, err := s.Read(ctx, user, id); err != nil {
		return Draft{}, err
	}
	var source []byte
	var version int64
	err := s.db.QueryRow(ctx, `SELECT draft_source,draft_version FROM study_progress
 WHERE account_id=$1 AND lesson_id=$2`, user, id).Scan(&source, &version)
	return Draft{string(source), version}, err
}

func (s *Service) SaveDraft(ctx context.Context, user int64, id string, d Draft) (Draft, error) {
	if _, err := s.Read(ctx, user, id); err != nil {
		return Draft{}, err
	}
	// Opening a lesson creates its progress row, including version zero.
	err := s.db.QueryRow(ctx, `UPDATE study_progress
 SET draft_source=$3, draft_version=draft_version+1
 WHERE account_id=$1 AND lesson_id=$2 AND draft_version=$4
 RETURNING draft_version`, user, id, []byte(d.Source), d.Version).Scan(&d.Version)
	if errors.Is(err, pgx.ErrNoRows) {
		return Draft{}, ErrConflict
	}
	return d, err
}

func (s *Service) Help(ctx context.Context, user int64, id string, level int) (string, error) {
	lesson, err := s.Read(ctx, user, id)
	if err != nil {
		return "", err
	}
	if level < 1 || level > 4 {
		return "", ErrLevel
	}
	if level < 4 {
		return lesson.Walkthrough.Hints[level-1], nil
	}
	tag, err := s.db.Exec(ctx, `UPDATE study_progress
 SET solution_revealed_at=COALESCE(solution_revealed_at,clock_timestamp())
 WHERE account_id=$1 AND lesson_id=$2`, user, id)
	if err != nil {
		return "", err
	}
	if tag.RowsAffected() != 1 {
		return "", ErrLocked
	}
	return lesson.Walkthrough.Code, nil
}

var ErrLevel = errors.New("invalid help level")
