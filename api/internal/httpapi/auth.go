package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"mime"
	"net/http"
	"time"

	"github.com/lnked/study/api/internal/auth"
	"github.com/lnked/study/api/internal/progress"
	"github.com/lnked/study/api/internal/runner"
)

type Login struct {
	ProductionRunner bool

	TelegramID    int64
	TelegramBot   string
	RunJob        func(context.Context, runner.Job) (runner.Result, error)
	AdminEmail    string
	Run           runner.Execute
	RunCalculator runner.ExecuteProject
	Service       *auth.Service
	Progress      *progress.Service
	Origin        string
	Dev           bool
}

func (l Login) runnerEnabled() bool { return l.Dev || l.ProductionRunner }

func (l Login) cookie(token string) *http.Cookie {
	name := "__Host-study"
	if l.Dev {
		name = "study-dev"
	}
	age := int(auth.SessionLifetime.Seconds())
	if token == "" {
		age = -1
	}
	return &http.Cookie{Name: name, Value: token, Path: "/", HttpOnly: true, Secure: !l.Dev, SameSite: http.SameSiteStrictMode, MaxAge: age}
}

func (l Login) register(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/v1/auth/code", l.handle)
	mux.HandleFunc("POST /api/v1/auth/verify", l.handle)
	mux.HandleFunc("POST /api/v1/auth/logout", l.handle)
	mux.HandleFunc("GET /api/v1/auth/session", l.handle)
}

func (l Login) handle(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	var in struct {
		Email string `json:"email"`
		Code  string `json:"code"`
	}
	if !l.checkPost(w, r, &in) {
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()
	var email, token string
	var err error
	if c, e := r.Cookie(l.cookie("").Name); e == nil {
		token = c.Value
	}
	switch r.URL.Path {
	case "/api/v1/auth/session":
		if token == "" || l.Service == nil {
			w.WriteHeader(401)
			return
		}
		var account auth.Account
		account, err = l.Service.Session(ctx, token)
		email = account.Email
		if errors.Is(err, auth.ErrInvalid) {
			w.WriteHeader(401)
			return
		}
	case "/api/v1/auth/logout":
		if l.Service == nil {
			// A configuration change can also switch the cookie name.
			other, _ := r.Cookie(Login{Dev: !l.Dev}.cookie("").Name)
			if token != "" || (other != nil && other.Value != "") {
				w.WriteHeader(http.StatusServiceUnavailable)
				return
			}
		} else if token != "" {
			err = l.Service.Logout(ctx, token)
		}
		if err == nil {
			http.SetCookie(w, l.cookie(""))
		}
	case "/api/v1/auth/code":
		if l.Service == nil {
			w.WriteHeader(503)
			return
		}
		err = l.Service.Request(auth.WithMailLocale(ctx, r.Header.Get("X-Study-Locale")), in.Email)
	case "/api/v1/auth/verify":
		if l.Service == nil {
			w.WriteHeader(503)
			return
		}
		email, token, err = l.Service.Verify(ctx, in.Email, in.Code)
		if err == nil {
			http.SetCookie(w, l.cookie(token))
		}
	}
	switch {
	case errors.Is(err, auth.ErrInvalid):
		w.WriteHeader(400)
	case errors.Is(err, auth.ErrLimited):
		w.Header().Set("Retry-After", "60")
		w.WriteHeader(429)
	case err != nil:
		w.WriteHeader(503)
	case email == "":
		w.WriteHeader(204)
	default:
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]string{"email": email})
	}
}

func (l Login) checkPost(w http.ResponseWriter, r *http.Request, in any) bool {
	if r.Method == http.MethodPost {
		if l.Origin == "" || r.Header.Get("Origin") != l.Origin {
			w.WriteHeader(403)
			return false
		}
		media, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
		if err != nil || media != "application/json" {
			w.WriteHeader(415)
			return false
		}
		limit := int64(4096)
		if r.Pattern == workRoute {
			// Up to six pairs of source files and six stdin/stdout tests each, including JSON escapes.
			limit = 8 << 20
		}
		if r.Pattern == studentPrefix+"note" {
			limit += 4000 * 12
		}
		if r.Pattern == runRoute || r.Pattern == checkRoute || r.Pattern == saveDraftRoute || r.Pattern == submitRoute || r.Pattern == saveProjectRoute || r.Pattern == runProjectRoute {
			// Allow JSON escapes for each source byte, the account email and metadata.
			limit += 6 * runner.MaxSource
		}
		dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, limit))
		dec.DisallowUnknownFields()
		if dec.Decode(in) != nil || dec.Decode(new(any)) != io.EOF {
			w.WriteHeader(400)
			return false
		}
	}
	return true
}
