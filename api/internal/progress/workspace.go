package progress

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/lnked/study/api/internal/runner"
	"github.com/lnked/study/api/internal/workbench"
)

type WorkKey struct {
	Stage   string `json:"stage"`
	Task    string `json:"task"`
	Variant int    `json:"variant"`
}

// Passed records earned project credit across draft revisions. Checks describe the current run.
type Document struct {
	Model    string `json:"model"`
	Logic    string `json:"logic"`
	Revision int64  `json:"revision"`
	Passed   bool   `json:"passed"`
}

func (s *Service) CheckWork(ctx context.Context, user int64, k WorkKey) error {
	if k.Task != "" {
		a, err := s.Assessment(ctx, user, k.Stage)
		if err != nil {
			return err
		}
		return a.CheckAttempt(Attempt{k.Task, k.Variant})
	}
	if _, ok := workbench.Find(k.Stage); !ok || k.Variant != 0 {
		return ErrUnknown
	}
	view, err := s.Map(ctx, user)
	if err != nil {
		return err
	}
	for _, m := range view.Modules {
		for _, stage := range m.Stages {
			if stage.ID == k.Stage && (stage.Status == "available" || stage.Status == "completed") {
				return nil
			}
		}
	}
	return ErrLocked
}

func (s *Service) Workspace(ctx context.Context, user int64, k WorkKey) (Document, error) {
	var d Document
	if err := s.CheckWork(ctx, user, k); err != nil {
		return d, err
	}
	err := s.db.QueryRow(ctx, `SELECT model,logic,revision,passed FROM study_workspace WHERE account_id=$1 AND stage_id=$2 AND task_id=$3 AND variant=$4`, user, k.Stage, k.Task, k.Variant).Scan(&d.Model, &d.Logic, &d.Revision, &d.Passed)
	if errors.Is(err, pgx.ErrNoRows) {
		return Document{}, nil
	}
	return d, err
}

func (s *Service) StoreWorkspace(ctx context.Context, user int64, k WorkKey, d Document, passed bool) (Document, error) {
	if err := s.CheckWork(ctx, user, k); err != nil {
		return Document{}, err
	}
	if len(d.Model)+len(d.Logic) > runner.MaxSource || strings.ContainsRune(d.Model+d.Logic, 0) || d.Revision < 0 || k.Task != "" && (d.Model != "" || passed) {
		return Document{}, ErrAttempt
	}
	args := []any{user, k.Stage, k.Task, k.Variant, d.Model, d.Logic, passed}
	query := `INSERT INTO study_workspace(account_id,stage_id,task_id,variant,model,logic,passed) VALUES ($1,$2,$3,$4,$5,$6,$7) ON CONFLICT DO NOTHING`
	if d.Revision > 0 {
		args = append(args, d.Revision)
		query = `UPDATE study_workspace SET model=$5,logic=$6,passed=$7 OR passed,revision=revision+1 WHERE account_id=$1 AND stage_id=$2 AND task_id=$3 AND variant=$4 AND revision=$8`
	}
	err := s.db.QueryRow(ctx, query+" RETURNING revision,passed", args...).Scan(&d.Revision, &d.Passed)
	if errors.Is(err, pgx.ErrNoRows) {
		return Document{}, ErrConflict
	}
	return d, err
}

type Score struct {
	Stage    string `json:"stage"`
	Task     string `json:"task"`
	Attempts int    `json:"attempts"`
	Correct  int    `json:"correct"`
}
type Insights struct {
	Required  []string   `json:"requiredProjects"`
	Admin     bool       `json:"admin"`
	Target    int        `json:"target"`
	Graduated *time.Time `json:"graduated"`
	Scores    []Score    `json:"scores"`
	Projects  []string   `json:"projects"`
}

func (s *Service) Insights(ctx context.Context, user int64) (Insights, error) {
	out := Insights{Required: workbench.RequiredProjects()}
	err := s.db.QueryRow(ctx, "SELECT target,graduated_at FROM study_goals WHERE account_id=$1", user).Scan(&out.Target, &out.Graduated)
	if errors.Is(err, pgx.ErrNoRows) {
		out.Target = 3
	} else if err != nil {
		return out, err
	}
	rows, err := s.db.Query(ctx, `SELECT stage_id,task_id,count(*),count(*) FILTER(WHERE correct) FROM study_attempts WHERE account_id=$1 AND stage_id!='' GROUP BY 1,2 ORDER BY count(*) FILTER(WHERE NOT correct) DESC,1,2`, user)
	if err != nil {
		return out, err
	}
	out.Scores, err = pgx.CollectRows(rows, pgx.RowToStructByPos[Score])
	if err != nil {
		return out, err
	}
	rows, err = s.db.Query(ctx, "SELECT stage_id FROM study_workspace WHERE account_id=$1 AND task_id='' AND passed ORDER BY stage_id", user)
	if err == nil {
		out.Projects, err = pgx.CollectRows(rows, pgx.RowTo[string])
	}
	return out, err
}
func (s *Service) SetGoal(ctx context.Context, user int64, target int) error {
	if target < 1 || target > 30 {
		return ErrAttempt
	}
	_, err := s.db.Exec(ctx, "INSERT INTO study_goals(account_id,target) VALUES($1,$2) ON CONFLICT(account_id) DO UPDATE SET target=$2", user, target)
	return err
}
func (s *Service) Graduate(ctx context.Context, user int64) error {
	view, err := s.Map(ctx, user)
	if err != nil {
		return err
	}
	for _, m := range view.Modules {
		for _, stage := range m.Stages {
			if stage.Status != "completed" {
				return ErrLocked
			}
		}
	}
	tag, err := s.db.Exec(ctx, `INSERT INTO study_goals(account_id,graduated_at)
 SELECT $1,now() WHERE (SELECT count(DISTINCT stage_id) FROM study_workspace WHERE account_id=$1 AND passed AND task_id='' AND stage_id=ANY($2::text[]))=cardinality($2::text[])
 ON CONFLICT(account_id) DO UPDATE SET graduated_at=coalesce(study_goals.graduated_at,now())`, user, workbench.RequiredProjects())
	if err == nil && tag.RowsAffected() == 0 {
		return ErrLocked
	}
	return err
}
