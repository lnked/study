package auth

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	_ "embed"
	"errors"
	"fmt"
	"math/big"
	"regexp"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

//go:embed migrations/001_auth.up.sql
var migration string

const SessionLifetime = 7 * 24 * time.Hour

var (
	ErrInvalid   = errors.New("invalid credentials")
	ErrLimited   = errors.New("too many attempts")
	emailPattern = regexp.MustCompile(`^[a-z0-9_%+-]+(\.[a-z0-9_%+-]+)*@[a-z0-9]([a-z0-9-]{0,61}[a-z0-9])?(\.[a-z0-9]([a-z0-9-]{0,61}[a-z0-9])?)+$`)
)

type Sender func(ctx context.Context, email, code string) error
type Service struct {
	db     *pgxpool.Pool
	secret []byte
	send   Sender
}

func New(ctx context.Context, db *pgxpool.Pool, secret string, send Sender) (*Service, error) {
	if len(secret) < 32 {
		return nil, errors.New("short auth secret")
	}
	// PostgreSQL executes this single batch in an implicit transaction.
	if _, err := db.Exec(ctx, migration); err != nil {
		return nil, err
	}
	return &Service{db: db, secret: []byte(secret), send: send}, nil
}

func (s *Service) digest(email, code string) []byte {
	mac := hmac.New(sha256.New, s.secret)
	mac.Write([]byte(email + "\x00" + code))
	return mac.Sum(nil)
}

func (s *Service) Request(ctx context.Context, email string) error {
	email = strings.ToLower(strings.TrimSpace(email))
	if len(email) > 254 || strings.IndexByte(email, '@') > 64 || !emailPattern.MatchString(email) {
		return ErrInvalid
	}
	if s.send == nil {
		return errors.New("delivery disabled")
	}
	return pgx.BeginFunc(ctx, s.db, func(tx pgx.Tx) error {
		var previous []byte
		err := tx.QueryRow(ctx, `INSERT INTO study_codes (email) VALUES ($1)
			ON CONFLICT (email) DO UPDATE SET sent_at=clock_timestamp(), attempts=0
			WHERE study_codes.sent_at <= clock_timestamp()-interval '60 seconds'
			RETURNING digest`, email).Scan(&previous)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrLimited
		}
		if err != nil {
			return err
		}
		for {
			n, err := rand.Int(rand.Reader, big.NewInt(1000000))
			if err != nil {
				return err
			}
			code := fmt.Sprintf("%06d", n)
			digest := s.digest(email, code)
			if hmac.Equal(digest, previous) {
				continue
			}
			if _, err := tx.Exec(ctx, "UPDATE study_codes SET digest=$1 WHERE email=$2", digest, email); err != nil {
				return err
			}
			return s.send(ctx, email, code)
		}
	})
}

func (s *Service) Verify(ctx context.Context, email, code string) (string, string, error) {
	email = strings.ToLower(strings.TrimSpace(email))
	tx, err := s.db.Begin(ctx)
	if err != nil {
		return "", "", err
	}
	defer tx.Rollback(ctx)
	var digest []byte
	var attempts int
	err = tx.QueryRow(ctx, `SELECT digest,attempts FROM study_codes
 WHERE email=$1 AND digest IS NOT NULL AND sent_at>clock_timestamp()-interval '10 minutes' FOR UPDATE`, email).Scan(&digest, &attempts)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", "", ErrInvalid
	}
	if err != nil {
		return "", "", err
	}
	if attempts >= 5 {
		return "", "", ErrLimited
	}
	if !hmac.Equal(s.digest(email, code), digest) {
		if _, err := tx.Exec(ctx, "UPDATE study_codes SET attempts=attempts+1 WHERE email=$1", email); err != nil {
			return "", "", err
		}
		if err := tx.Commit(ctx); err != nil {
			return "", "", err
		}
		return "", "", ErrInvalid
	}
	// Retain sent_at so a successful login cannot bypass the resend cooldown.
	if _, err := tx.Exec(ctx, "UPDATE study_codes SET digest=NULL WHERE email=$1", email); err != nil {
		return "", "", err
	}
	var id int64
	if err := tx.QueryRow(ctx, `INSERT INTO study_accounts (email) VALUES ($1)
 ON CONFLICT (email) DO UPDATE SET email=EXCLUDED.email RETURNING id`, email).Scan(&id); err != nil {
		return "", "", err
	}
	token := rand.Text()
	hash := sha256.Sum256([]byte(token))
	if _, err := tx.Exec(ctx, `INSERT INTO study_sessions (digest,account_id,expires_at)
 VALUES ($1,$2,clock_timestamp()+$3 * interval '1 second')`, hash[:], id, SessionLifetime.Seconds()); err != nil {
		return "", "", err
	}
	if err := tx.Commit(ctx); err != nil {
		return "", "", err
	}
	return email, token, nil
}

type Account struct {
	ID    int64
	Email string
}

func (s *Service) Session(ctx context.Context, token string) (Account, error) {
	hash := sha256.Sum256([]byte(token))
	var account Account
	err := s.db.QueryRow(ctx, `SELECT account_id,email FROM study_sessions JOIN study_accounts ON account_id=id
 WHERE digest=$1 AND expires_at>clock_timestamp()`, hash[:]).Scan(&account.ID, &account.Email)
	if errors.Is(err, pgx.ErrNoRows) {
		return Account{}, ErrInvalid
	}
	return account, err
}

func (s *Service) Logout(ctx context.Context, token string) error {
	hash := sha256.Sum256([]byte(token))
	_, err := s.db.Exec(ctx, "DELETE FROM study_sessions WHERE digest=$1", hash[:])
	return err
}

// Erase binds deletion to both the current session and the confirmation email.
func (s *Service) Erase(ctx context.Context, token string, id int64, email string) error {
	return pgx.BeginFunc(ctx, s.db, func(tx pgx.Tx) error {
		hash := sha256.Sum256([]byte(token))
		var active int64
		err := tx.QueryRow(ctx, "SELECT account_id FROM study_sessions WHERE digest=$1 AND account_id=$2 AND expires_at>clock_timestamp() FOR UPDATE", hash[:], id).Scan(&active)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrInvalid
		}
		if err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, "DELETE FROM study_codes WHERE email=$1", email); err != nil {
			return err
		}
		tag, err := tx.Exec(ctx, "DELETE FROM study_accounts WHERE id=$1 AND email=$2", id, email)
		if err == nil && tag.RowsAffected() != 1 {
			return ErrInvalid
		}
		return err
	})
}
