package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/lnked/study/api/internal/reminders"
)

type bot struct {
	id          int64
	name, token string
	offset      int64
	client      *http.Client
}
type update struct {
	ID      int64 `json:"update_id"`
	Message struct {
		Text string `json:"text"`
		Chat struct {
			ID   int64  `json:"id"`
			Type string `json:"type"`
		} `json:"chat"`
	} `json:"message"`
}

var errBot = errors.New("telegram unavailable")

// Never include the request URL, bot token, private chat identifiers or messages in logs.
func (b *bot) call(ctx context.Context, method string, body, out any) error {
	data, err := json.Marshal(body)
	if err != nil {
		return errBot
	}
	r, err := http.NewRequestWithContext(ctx, "POST", "https://api.telegram.org/bot"+b.token+"/"+method, bytes.NewReader(data))
	if err != nil {
		return errBot
	}
	r.Header.Set("Content-Type", "application/json")
	res, err := b.client.Do(r)
	if err != nil {
		return errBot
	}
	defer res.Body.Close()
	var envelope struct {
		OK     bool            `json:"ok"`
		Result json.RawMessage `json:"result"`
	}
	if res.StatusCode != 200 || json.NewDecoder(io.LimitReader(res.Body, 4<<20)).Decode(&envelope) != nil || !envelope.OK {
		return errBot
	}
	if out != nil && json.Unmarshal(envelope.Result, out) != nil {
		return errBot
	}
	return nil
}
func (b *bot) tick(ctx context.Context, db *pgxpool.Pool, now time.Time, body string) (int, error) {
	var identity struct {
		ID       int64  `json:"id"`
		Username string `json:"username"`
	}
	if b.id < 1 || b.name == "" || b.token == "" || b.call(ctx, "getMe", struct{}{}, &identity) != nil || identity.ID != b.id || !strings.EqualFold(identity.Username, b.name) {
		return 0, errBot
	}
	// Drain pending opt-outs before selecting recipients. Leave new messages for the next tick.
	for {
		var updates []update
		if err := b.call(ctx, "getUpdates", map[string]any{"offset": b.offset, "allowed_updates": []string{"message"}, "limit": 100}, &updates); err != nil {
			return 0, err
		}
		for _, u := range updates {
			if u.Message.Chat.Type == "private" {
				if e := reminders.Command(ctx, db, b.id, u.Message.Chat.ID, u.Message.Text); e != nil {
					return 0, e
				}
			}
			b.offset = u.ID + 1
		}
		if len(updates) < 100 {
			break
		}
	}
	return reminders.TelegramTick(ctx, db, b.id, now, func(ctx context.Context, to string) error {
		return b.call(ctx, "sendMessage", map[string]string{"chat_id": to, "text": body + "\n/stop"}, nil)
	})
}
func configuredBot(name, token string) *bot {
	if name == "" && token == "" {
		return nil
	}
	return &bot{name: name, token: token, client: &http.Client{Timeout: 5 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}}
}
