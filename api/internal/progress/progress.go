package progress

import (
	"context"
	_ "embed"
	"errors"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/lnked/study/api/internal/course"
)

//go:embed migrations/002_progress.up.sql
var migration string

//go:embed migrations/003_drafts.up.sql
var draftMigration string

//go:embed migrations/004_assessments.up.sql
var assessmentMigration string

//go:embed migrations/005_calculator.up.sql
var calculatorMigration string

//go:embed migrations/006_student.up.sql
var studentMigration string

//go:embed migrations/007_workspace.up.sql
var workspaceMigration string

//go:embed migrations/008_telegram.up.sql
var telegramMigration string

type Service struct {
	db      *pgxpool.Pool
	catalog course.Course
}

func New(ctx context.Context, db *pgxpool.Pool, c course.Course) (*Service, error) {
	if _, err := db.Exec(ctx, migration+"\n"+draftMigration+"\n"+assessmentMigration+"\n"+calculatorMigration+"\n"+studentMigration+"\n"+workspaceMigration+"\n"+telegramMigration); err != nil {
		return nil, err
	}
	return &Service{db: db, catalog: c}, nil
}

type Overview struct {
	lessons      map[string]Lesson
	ready        map[string]bool
	LastLessonID string   `json:"lastLessonId"`
	Modules      []Module `json:"modules"`
}

type Module struct {
	ID     string  `json:"id"`
	Title  string  `json:"title"`
	Stages []Stage `json:"stages"`
}

type Stage struct {
	Project bool      `json:"project,omitempty"`
	ID      string    `json:"id"`
	Title   string    `json:"title"`
	Status  string    `json:"status"`
	Reason  string    `json:"reason"`
	Lessons []Summary `json:"lessons"`
}

type Summary struct {
	ID        string `json:"id"`
	Title     string `json:"title"`
	Completed bool   `json:"completed"`
}

type Lesson struct {
	Walkthrough course.Walkthrough `json:"walkthrough"`
	Summary
	Text string `json:"text"`
}

var (
	ErrUnknown = errors.New("unknown lesson")
	ErrLocked  = errors.New("lesson unavailable")
)

type record struct {
	opened    int64
	completed bool
}

type history struct {
	lessons map[string]record
	passed  map[string]bool
}

func (s *Service) load(ctx context.Context, user int64) (history, error) {
	// One statement gives the map and all access checks a consistent snapshot.
	rows, err := s.db.Query(ctx, `SELECT lesson_id,opened,completed,false FROM study_progress WHERE account_id=$1
 UNION ALL SELECT stage_id,0,passed,true FROM study_assessments WHERE account_id=$1
 UNION ALL SELECT 'calculator',0,passed,true FROM study_calculator WHERE account_id=$1`, user)
	if err != nil {
		return history{}, err
	}
	defer rows.Close()
	h := history{lessons: make(map[string]record), passed: make(map[string]bool)}
	for rows.Next() {
		var id string
		var r record
		var stage bool
		if err := rows.Scan(&id, &r.opened, &r.completed, &stage); err != nil {
			return history{}, err
		}
		if stage {
			h.passed[id] = r.completed
		} else {
			h.lessons[id] = r
		}
	}
	return h, rows.Err()
}

// The map and direct requests use the same prerequisite rules.
func (h history) overview(c course.Course) Overview {
	var latest int64
	out := Overview{lessons: make(map[string]Lesson), ready: make(map[string]bool)}
	stages := make(map[string]Stage)
	for _, m := range c.Modules {
		module := Module{ID: m.ID, Title: m.Title}
		for _, s := range m.Stages {
			out.ready[s.ID] = false
			view := Stage{Project: s.ID == "calculator", ID: s.ID, Title: s.Title, Lessons: []Summary{}}
			switch {
			case len(s.Lessons) == 0 && !view.Project:
				view.Status = "unpublished"
				view.Reason = "Уроки ещё не опубликованы"
			case s.Requires != "" && stages[s.Requires].Status != "completed":
				view.Status = "locked"
				for _, lesson := range s.Lessons {
					out.lessons[lesson.ID] = Lesson{}
				}
				view.Reason = "Завершите этап «" + stages[s.Requires].Title + "»"
			default:
				view.Status = "available"
				allDone := true
				for _, lesson := range s.Lessons {
					done := h.lessons[lesson.ID].completed
					summary := Summary{lesson.ID, lesson.Title, done}
					view.Lessons = append(view.Lessons, summary)
					out.lessons[lesson.ID] = Lesson{Summary: summary, Text: lesson.Text, Walkthrough: lesson.Walkthrough}
					if n := h.lessons[lesson.ID].opened; n > latest {
						latest = n
						out.LastLessonID = lesson.ID
					}
					if !done {
						allDone = false
					}
				}
				out.ready[s.ID] = allDone && !view.Project
				if allDone && h.passed[s.ID] {
					view.Status = "completed"
				}
			}
			stages[s.ID] = view
			module.Stages = append(module.Stages, view)
		}
		out.Modules = append(out.Modules, module)
	}
	return out
}

func (s *Service) Map(ctx context.Context, user int64) (Overview, error) {
	h, err := s.load(ctx, user)
	if err != nil {
		return Overview{}, err
	}
	return h.overview(s.catalog), nil
}

func (s *Service) lesson(ctx context.Context, user int64, id string, requireOpened bool) (Lesson, error) {
	h, err := s.load(ctx, user)
	if err != nil {
		return Lesson{}, err
	}
	lesson, known := h.overview(s.catalog).lessons[id]
	if !known {
		return Lesson{}, ErrUnknown
	}
	if lesson.ID == "" || requireOpened && h.lessons[id].opened == 0 {
		return Lesson{}, ErrLocked
	}
	return lesson, nil
}

func (s *Service) Read(ctx context.Context, user int64, id string) (Lesson, error) {
	return s.lesson(ctx, user, id, true)
}

func (s *Service) Open(ctx context.Context, user int64, id string) (Lesson, error) {
	lesson, err := s.lesson(ctx, user, id, false)
	if err != nil {
		return Lesson{}, err
	}
	err = s.db.QueryRow(ctx, `INSERT INTO study_progress(account_id,lesson_id) VALUES ($1,$2)
 ON CONFLICT(account_id,lesson_id) DO UPDATE SET opened=DEFAULT RETURNING completed`, user, id).Scan(&lesson.Completed)
	return lesson, err
}

func (s *Service) Complete(ctx context.Context, user int64, id string) error {
	lesson, err := s.Read(ctx, user, id)
	if err != nil || lesson.Completed {
		return err
	}
	_, err = s.db.Exec(ctx, "UPDATE study_progress SET completed=true,completed_at=now() WHERE account_id=$1 AND lesson_id=$2 AND NOT completed", user, id)
	return err
}
