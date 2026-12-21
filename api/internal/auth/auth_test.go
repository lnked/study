package auth

import (
	"context"
	"crypto/rand"
	_ "embed"
	"errors"
	"testing"

	"github.com/lnked/study/api/internal/testdb"
)

//go:embed migrations/001_auth.down.sql
var rollback string

func TestLocalMail(t *testing.T) {
	for _, addr := range []string{"example.org:25", "192.0.2.1:1025", "bad"} {
		if _, err := LocalMail(addr); err == nil {
			t.Error("allowed non-loopback SMTP")
		}
	}
	if _, err := LocalMail("127.0.0.1:10291"); err != nil {
		t.Fatal(err)
	}
}

func TestLogin(t *testing.T) {
	db := testdb.New(t)
	ctx := t.Context()
	codes := map[string]string{}
	fail := false
	sender := func(_ context.Context, email, code string) error {
		if fail {
			return errors.New("delivery failed")
		}
		codes[email] = code
		return nil
	}
	secret := rand.Text() + rand.Text()
	s, err := New(ctx, db, secret, sender)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := New(ctx, db, secret, sender); err != nil {
		t.Fatal("migration not repeatable")
	}
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	exec := func(sql string, args ...any) { t.Helper(); _, err := db.Exec(ctx, sql, args...); must(err) }
	const a = "alice@example.test"
	const b = "bob@example.test"
	must(s.Request(ctx, " Alice@example.test "))
	if len(codes[a]) != 6 {
		t.Fatal("missing six-digit code")
	}
	if !errors.Is(s.Request(ctx, a), ErrLimited) {
		t.Fatal("resend allowed")
	}
	rejected := func(email, code string, want error) {
		t.Helper()
		_, token, err := s.Verify(ctx, email, code)
		if !errors.Is(err, want) || token != "" {
			t.Fatalf("expected %v, got %v", want, err)
		}
	}
	for range 5 {
		rejected(a, "bad", ErrInvalid)
	}
	rejected(a, codes[a], ErrLimited)
	exec("UPDATE study_codes SET sent_at=now()-interval '11 minutes' WHERE email=$1", a)
	rejected(a, codes[a], ErrInvalid)
	must(s.Request(ctx, a))
	old := codes[a]
	exec("UPDATE study_codes SET sent_at=now()-interval '61 seconds' WHERE email=$1", a)
	must(s.Request(ctx, a))
	rejected(a, old, ErrInvalid)
	type result struct {
		token string
		err   error
	}
	results := make(chan result, 2)
	for range 2 {
		go func() { _, token, err := s.Verify(ctx, a, codes[a]); results <- result{token, err} }()
	}
	first, second := <-results, <-results
	if first.err != nil {
		first, second = second, first
	}
	must(first.err)
	if !errors.Is(second.err, ErrInvalid) || second.token != "" {
		t.Fatal("code accepted twice")
	}
	rejected(a, codes[a], ErrInvalid)
	must(s.Request(ctx, b))
	exec("UPDATE study_codes SET sent_at=now()-interval '61 seconds' WHERE email=$1", b)
	fail = true
	if s.Request(ctx, b) == nil {
		t.Fatal("failed delivery accepted")
	}
	_, other, err := s.Verify(ctx, b, codes[b])
	must(err)
	for token, want := range map[string]string{first.token: a, other: b} {
		got, err := s.Session(ctx, token)
		must(err)
		if got.Email != want {
			t.Fatal("wrong session owner")
		}
	}
	must(s.Logout(ctx, first.token))
	if _, err := s.Session(ctx, first.token); !errors.Is(err, ErrInvalid) {
		t.Fatal("session not revoked")
	}
	if got, err := s.Session(ctx, other); got.Email != b || err != nil {
		t.Fatal("other session affected")
	}
	exec("UPDATE study_sessions SET expires_at=now()-interval '1 second'")
	if _, err := s.Session(ctx, other); !errors.Is(err, ErrInvalid) {
		t.Fatal("expired session accepted")
	}
	exec(rollback)
	var count int
	must(db.QueryRow(ctx, `SELECT count(*) FROM information_schema.tables WHERE table_schema=current_schema()`).Scan(&count))
	if count != 0 {
		t.Fatal("rollback left tables")
	}
}
