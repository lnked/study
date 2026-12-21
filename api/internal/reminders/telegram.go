package reminders

import (
	"context"
	"crypto/sha256"
	"errors"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Telegram updates must come from the bot transport, never an HTTP request to study.
func Command(ctx context.Context, db *pgxpool.Pool, botID, chat int64, text string) error {
	if chat <= 0 {
		return nil
	}
	if text == "/stop" {
		_, err := db.Exec(ctx, "DELETE FROM study_telegram WHERE chat_id=$1 AND bot_id=$2", chat, botID)
		return err
	}
	code, ok := strings.CutPrefix(text, "/start ")
	if !ok || len(code) < 20 || len(code) > 64 {
		return nil
	}
	sum := sha256.Sum256([]byte(code))
	_, err := db.Exec(ctx, `UPDATE study_telegram SET chat_id=$1,challenge=NULL,expires_at=NULL
 WHERE bot_id=$3 AND challenge=$2 AND expires_at>clock_timestamp() AND NOT EXISTS(SELECT FROM study_telegram WHERE chat_id=$1 AND bot_id=$3)`, chat, sum[:], botID)
	return err
}

type telegramJob struct {
	User, Revision, Chat int64
	Day                  string
}

func TelegramTick(ctx context.Context, db *pgxpool.Pool, botID int64, now time.Time, send Send) (int, error) {
	rows, err := db.Query(ctx, `SELECT account_id,revision,chat_id,to_char(local_now,'YYYY-MM-DD')
 FROM (SELECT s.*,t.chat_id,$1::timestamptz AT TIME ZONE timezone AS local_now
 FROM study_settings s JOIN study_telegram t USING(account_id) WHERE t.bot_id=$2 AND t.chat_id IS NOT NULL) q
 WHERE extract(isodow FROM local_now)::integer=ANY(weekdays) AND to_char(local_now,'HH24:MI')=local_time
 AND NOT EXISTS(SELECT FROM study_telegram_days d WHERE d.account_id=q.account_id AND day=local_now::date)
 ORDER BY account_id`, now, botID)
	if err != nil {
		return 0, err
	}
	jobs, err := pgx.CollectRows(rows, pgx.RowToStructByPos[telegramJob])
	if err != nil {
		return 0, err
	}
	count := 0
	for _, j := range jobs {
		ok, e := deliverTelegram(ctx, db, botID, j, send)
		if e != nil {
			return count, e
		}
		if ok {
			count++
		}
	}
	return count, nil
}
func deliverTelegram(ctx context.Context, db *pgxpool.Pool, botID int64, j telegramJob, send Send) (bool, error) {
	tag, err := db.Exec(ctx, `INSERT INTO study_telegram_days(account_id,day,state)
 SELECT account_id,$2::text::date,'claimed' FROM study_accounts a JOIN study_telegram t ON t.account_id=a.id WHERE a.id=$1 AND t.chat_id=$3 AND t.bot_id=$4 ON CONFLICT DO NOTHING`, j.User, j.Day, j.Chat, botID)
	if err != nil || tag.RowsAffected() == 0 {
		return false, err
	}
	sent := false
	err = pgx.BeginFunc(ctx, db, func(tx pgx.Tx) error {
		var chat int64
		e := tx.QueryRow(ctx, `SELECT t.chat_id FROM study_telegram t JOIN study_settings s USING(account_id)
 WHERE account_id=$1 AND revision=$2 AND t.chat_id=$3 AND t.bot_id=$4 FOR UPDATE OF t,s`, j.User, j.Revision, j.Chat, botID).Scan(&chat)
		if errors.Is(e, pgx.ErrNoRows) {
			_, e = tx.Exec(ctx, "DELETE FROM study_telegram_days WHERE account_id=$1 AND day=$2::text::date AND state='claimed'", j.User, j.Day)
			return e
		}
		if e != nil {
			return e
		}
		state := "failed"
		if send(ctx, strconv.FormatInt(chat, 10)) == nil {
			state = "sent"
			sent = true
		}
		_, e = tx.Exec(ctx, "UPDATE study_telegram_days SET state=$3 WHERE account_id=$1 AND day=$2::text::date", j.User, j.Day, state)
		return e
	})
	return sent, err
}
