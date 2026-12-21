package progress

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
)

type TelegramStatus struct {
	Bot    string `json:"bot"`
	Linked bool   `json:"linked"`
	Code   string `json:"code,omitempty"`
}

func (s *Service) Telegram(ctx context.Context, user, botID int64, bot, action string) (TelegramStatus, error) {
	if botID < 1 {
		bot = ""
	}
	out := TelegramStatus{Bot: bot}
	switch action {
	case "telegram":
		err := s.db.QueryRow(ctx, "SELECT EXISTS(SELECT FROM study_telegram WHERE account_id=$1 AND bot_id=$2 AND chat_id IS NOT NULL)", user, botID).Scan(&out.Linked)
		return out, err
	case "telegram-unlink":
		_, err := s.db.Exec(ctx, "DELETE FROM study_telegram WHERE account_id=$1", user)
		return out, err
	case "telegram-link":
		if bot == "" {
			return out, ErrLocked
		}
		out.Code = rand.Text()
		digest := sha256.Sum256([]byte(out.Code))
		tag, err := s.db.Exec(ctx, `INSERT INTO study_telegram(account_id,bot_id,challenge,expires_at)
 SELECT account_id,$3,$2,clock_timestamp()+interval '10 minutes' FROM study_settings
 WHERE account_id=$1 AND cardinality(weekdays)>0
 ON CONFLICT(account_id) DO UPDATE SET bot_id=excluded.bot_id,chat_id=NULL,challenge=excluded.challenge,expires_at=excluded.expires_at
 WHERE study_telegram.chat_id IS NULL OR study_telegram.bot_id<>excluded.bot_id`, user, digest[:], botID)
		if err == nil && tag.RowsAffected() != 1 {
			return TelegramStatus{}, ErrConflict
		}
		return out, err
	default:
		return out, ErrAttempt
	}
}
