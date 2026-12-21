package progress

import (
	"context"
	"errors"
	"slices"
	"strings"
	"time"
	_ "time/tzdata"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
)

type Settings struct {
	Revision     int64  `json:"revision"`
	Theme        string `json:"theme"`
	Timezone     string `json:"timezone"`
	Weekdays     []int  `json:"weekdays"`
	Time         string `json:"time"`
	EmailEnabled bool   `json:"emailEnabled"`
}

func (p Settings) valid() bool {
	if p.Theme != "system" && p.Theme != "dark" && p.Theme != "light" {
		return false
	}
	if p.Timezone == "" || p.Timezone == "Local" || len(p.Timezone) > 100 {
		return false
	}
	if _, err := time.LoadLocation(p.Timezone); err != nil {
		return false
	}
	if _, err := time.Parse("15:04", p.Time); err != nil || len(p.Time) != 5 {
		return false
	}
	if p.Weekdays == nil || len(p.Weekdays) > 7 || p.EmailEnabled && len(p.Weekdays) == 0 {
		return false
	}
	seen := [8]bool{}
	for _, d := range p.Weekdays {
		if d < 1 || d > 7 || seen[d] {
			return false
		}
		seen[d] = true
	}
	return true
}

func (s *Service) SetSettings(ctx context.Context, user int64, p Settings) error {
	if p.Revision < 0 || !p.valid() {
		return ErrAttempt
	}
	var known bool
	if err := s.db.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM pg_timezone_names WHERE name=$1)`, p.Timezone).Scan(&known); err != nil {
		return err
	}
	if !known {
		return ErrAttempt
	}

	// Revision zero is creation only. A stale form must never undo an opt-out.
	args := []any{user, p.Theme, p.Timezone, p.Weekdays, p.Time, p.EmailEnabled}
	query := `INSERT INTO study_settings(account_id,theme,timezone,weekdays,local_time,email_enabled)
 VALUES($1,$2,$3,$4,$5,$6) ON CONFLICT(account_id) DO NOTHING`
	if p.Revision > 0 {
		query = `UPDATE study_settings SET theme=$2,timezone=$3,weekdays=$4,local_time=$5,email_enabled=$6,revision=revision+1
 WHERE account_id=$1 AND revision=$7`
		args = append(args, p.Revision)
	}
	tag, err := s.db.Exec(ctx, query, args...)
	if err == nil && tag.RowsAffected() == 0 {
		return ErrConflict
	}
	return err
}

type Skill struct {
	StageID  string    `json:"stageId"`
	Title    string    `json:"title"`
	EarnedAt time.Time `json:"earnedAt"`
}
type Review struct {
	StageID  string `json:"stageId"`
	Title    string `json:"title"`
	Interval int    `json:"interval"`
	Date     string `json:"date"`
	Due      bool   `json:"due"`
}
type Activity struct {
	Date  string `json:"date"`
	Count int    `json:"count"`
}
type Bookmark struct {
	LessonID string `json:"lessonId"`
	Step     int    `json:"step"`
}
type Note struct {
	ID       int64  `json:"id"`
	LessonID string `json:"lessonId"`
	Step     int    `json:"step"`
	Text     string `json:"text"`
}
type Student struct {
	Settings  Settings   `json:"settings"`
	Skills    []Skill    `json:"skills"`
	Reviews   []Review   `json:"reviews"`
	Activity  []Activity `json:"activity"`
	Notes     []Note     `json:"notes"`
	Bookmarks []Bookmark `json:"bookmarks"`
}

func (s *Service) checkStep(ctx context.Context, user int64, id string, step int) error {
	l, err := s.Read(ctx, user, id)
	if err != nil {
		return err
	}
	if step < 0 || step >= len(l.Walkthrough.Steps) {
		return ErrAttempt
	}
	return nil
}

func (s *Service) SaveNote(ctx context.Context, user int64, n Note) error {
	if n.ID < 0 || strings.TrimSpace(n.Text) == "" || utf8.RuneCountInString(n.Text) > 4000 || strings.ContainsRune(n.Text, 0) {
		return ErrAttempt
	}
	if err := s.checkStep(ctx, user, n.LessonID, n.Step); err != nil {
		return err
	}
	if n.ID == 0 {
		_, err := s.db.Exec(ctx, "INSERT INTO study_notes(account_id,lesson_id,step,body) VALUES($1,$2,$3,$4)", user, n.LessonID, n.Step, n.Text)
		return err
	}
	tag, err := s.db.Exec(ctx, "UPDATE study_notes SET lesson_id=$3,step=$4,body=$5 WHERE account_id=$1 AND id=$2", user, n.ID, n.LessonID, n.Step, n.Text)
	if err == nil && tag.RowsAffected() == 0 {
		return ErrUnknown
	}
	return err
}

func (s *Service) DeleteNote(ctx context.Context, user, id int64) error {
	tag, err := s.db.Exec(ctx, "DELETE FROM study_notes WHERE account_id=$1 AND id=$2", user, id)
	if err == nil && tag.RowsAffected() == 0 {
		return ErrUnknown
	}
	return err
}

func (s *Service) Bookmark(ctx context.Context, user int64, b Bookmark, enabled bool) error {
	q := "DELETE FROM study_bookmarks WHERE account_id=$1 AND lesson_id=$2 AND step=$3"
	if enabled {
		if err := s.checkStep(ctx, user, b.LessonID, b.Step); err != nil {
			return err
		}
		q = "INSERT INTO study_bookmarks(account_id,lesson_id,step) VALUES ($1,$2,$3) ON CONFLICT DO NOTHING"
	}
	_, err := s.db.Exec(ctx, q, user, b.LessonID, b.Step)
	return err
}

var intervals = []int{1, 3, 7, 14}

// Calendar days are counted from the original achievement in the current
// timezone. Matching the next interval makes retries safe after a lost reply.
func (s *Service) Review(ctx context.Context, user int64, stage string, interval int) error {
	index := slices.Index(intervals, interval)
	if index < 0 {
		return ErrAttempt
	}
	tag, err := s.db.Exec(ctx, `WITH zone AS (SELECT coalesce((SELECT timezone FROM study_settings WHERE account_id=$1),'UTC') AS tz)
 UPDATE study_skills SET reviews=array_append(reviews,now()) FROM zone
 WHERE account_id=$1 AND stage_id=$2 AND cardinality(reviews)=$3
 AND (earned_at AT TIME ZONE tz)::date+$4::int <= (now() AT TIME ZONE tz)::date`, user, stage, index, interval)
	if err == nil && tag.RowsAffected() == 0 {
		return ErrConflict
	}
	return err
}

func collect[T any](ctx context.Context, tx pgx.Tx, query string, args ...any) ([]T, error) {
	rows, err := tx.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByPos[T])
}

func (s *Service) Student(ctx context.Context, user int64) (Student, error) {
	out := Student{Skills: []Skill{}, Reviews: []Review{}}
	err := pgx.BeginTxFunc(ctx, s.db, pgx.TxOptions{IsoLevel: pgx.RepeatableRead, AccessMode: pgx.ReadOnly}, func(tx pgx.Tx) error {
		p := &out.Settings
		err := tx.QueryRow(ctx, `SELECT theme,timezone,weekdays,local_time,email_enabled,revision FROM study_settings WHERE account_id=$1`, user).Scan(&p.Theme, &p.Timezone, &p.Weekdays, &p.Time, &p.EmailEnabled, &p.Revision)
		if errors.Is(err, pgx.ErrNoRows) {
			*p = Settings{Theme: "system", Timezone: "UTC", Weekdays: []int{}, Time: "19:00"}
		} else if err != nil {
			return err
		}
		out.Notes, err = collect[Note](ctx, tx, "SELECT id,lesson_id,step,body FROM study_notes WHERE account_id=$1 ORDER BY id DESC", user)
		if err != nil {
			return err
		}
		out.Bookmarks, err = collect[Bookmark](ctx, tx, "SELECT lesson_id,step FROM study_bookmarks WHERE account_id=$1 ORDER BY lesson_id,step", user)
		if err != nil {
			return err
		}
		out.Activity, err = collect[Activity](ctx, tx, `SELECT to_char(event AT TIME ZONE $2,'YYYY-MM-DD'), count(*) FROM (
 SELECT completed_at AS event FROM study_progress WHERE account_id=$1 AND completed_at IS NOT NULL
 UNION ALL SELECT created_at FROM study_attempts WHERE account_id=$1
 UNION ALL SELECT unnest(reviews) FROM study_skills WHERE account_id=$1
 UNION ALL SELECT earned_at FROM study_skills WHERE account_id=$1 AND stage_id='calculator'
 ) activity GROUP BY 1 ORDER BY 1 DESC`, user, p.Timezone)
		if err != nil {
			return err
		}
		type row struct {
			ID     string
			Earned time.Time
			Next   *int
			Date   *string
			Due    *bool
		}
		skills, err := collect[row](ctx, tx, `SELECT stage_id,earned_at,days,to_char(review_day,'YYYY-MM-DD'),review_day<=(now() AT TIME ZONE $2)::date
 FROM (SELECT *, (earned_at AT TIME ZONE $2)::date + days AS review_day
 FROM (SELECT stage_id,earned_at,($3::int[])[1+cardinality(reviews)] AS days FROM study_skills WHERE account_id=$1) intervals) queue
 ORDER BY review_day,stage_id`, user, p.Timezone, intervals)
		if err != nil {
			return err
		}
		titles := map[string]string{}
		for _, module := range s.catalog.Modules {
			for _, stage := range module.Stages {
				titles[stage.ID] = stage.Title
			}
		}
		for _, r := range skills {
			title := titles[r.ID]
			if title == "" {
				title = r.ID
			}
			out.Skills = append(out.Skills, Skill{r.ID, title, r.Earned})
			if r.Next != nil {
				out.Reviews = append(out.Reviews, Review{r.ID, title, *r.Next, *r.Date, *r.Due})
			}
		}
		return nil
	})
	return out, err
}
