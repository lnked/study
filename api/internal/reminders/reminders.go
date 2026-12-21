// Package reminders delivers only opted-in study reminders. Account creation
// already requires proof of inbox ownership; jobs never carry an email address.
package reminders

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Send func(context.Context, string) error

type job struct {
	user, revision int64
	day            string
}

func due(ctx context.Context, db *pgxpool.Pool, now time.Time) ([]job, error) {
	rows, err := db.Query(ctx, `SELECT account_id,revision,to_char(local_now,'YYYY-MM-DD')
 FROM (SELECT *, $1::timestamptz AT TIME ZONE timezone AS local_now FROM study_settings WHERE email_enabled) s
 WHERE extract(isodow FROM local_now)::integer=ANY(weekdays)
 AND to_char(local_now,'HH24:MI')=local_time
 AND NOT EXISTS (SELECT 1 FROM study_reminders r WHERE r.account_id=s.account_id AND r.day=local_now::date)
 ORDER BY account_id`, now)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (job, error) {
		var j job
		err := row.Scan(&j.user, &j.revision, &j.day)
		return j, err
	})
}

// Reserve durably before SMTP. If delivery is ambiguous (including a process
// crash), prefer a missed reminder over sending another copy.
func deliver(ctx context.Context, db *pgxpool.Pool, j job, send Send) (bool, error) {
	tag, err := db.Exec(ctx, `INSERT INTO study_reminders(account_id,day,state)
 SELECT account_id,$3::text::date,'claimed' FROM study_settings
 WHERE account_id=$1 AND revision=$2 AND email_enabled ON CONFLICT DO NOTHING`, j.user, j.revision, j.day)
	if err != nil || tag.RowsAffected() == 0 {
		return false, err
	}
	var sent bool
	err = pgx.BeginFunc(ctx, db, func(tx pgx.Tx) error {
		var address string
		// Serialize with opt-out and schedule changes right up to delivery.
		err := tx.QueryRow(ctx, `SELECT email FROM study_settings s JOIN study_accounts a ON a.id=s.account_id
 WHERE account_id=$1 AND revision=$2 AND email_enabled FOR UPDATE OF s`, j.user, j.revision).Scan(&address)
		if errors.Is(err, pgx.ErrNoRows) {
			_, err = tx.Exec(ctx, `DELETE FROM study_reminders WHERE account_id=$1 AND day=$2::text::date AND state='claimed'`, j.user, j.day)
			return err
		}
		if err != nil {
			return err
		}
		state := "failed"
		if send(ctx, address) == nil {
			sent = true
			state = "sent"
		}
		_, err = tx.Exec(ctx, `UPDATE study_reminders SET state=$3 WHERE account_id=$1 AND day=$2::text::date`, j.user, j.day, state)
		return err
	})
	return sent, err
}

// Tick processes a single minute. Duplicate scheduler invocations are harmless.
func Tick(ctx context.Context, db *pgxpool.Pool, now time.Time, send Send) (int, error) {
	jobs, err := due(ctx, db, now)
	if err != nil {
		return 0, err
	}
	sent := 0
	for _, j := range jobs {
		ok, err := deliver(ctx, db, j, send)
		if err != nil {
			return sent, err
		}
		if ok {
			sent++
		}
	}
	return sent, nil
}
