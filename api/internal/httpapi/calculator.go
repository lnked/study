package httpapi

import (
	"context"
	"errors"
	"net/http"
	"time"

	"github.com/lnked/study/api/internal/auth"
	"github.com/lnked/study/api/internal/progress"
	"github.com/lnked/study/api/internal/runner"
)

const (
	projectPath        = "POST /api/v1/projects/calculator/"
	readProjectRoute   = projectPath + "read"
	saveProjectRoute   = projectPath + "save"
	runProjectRoute    = projectPath + "run"
	submitProjectRoute = projectPath + "submit"
)

func (l Login) registerCalculator(mux *http.ServeMux) {
	for _, route := range []string{readProjectRoute, saveProjectRoute, runProjectRoute, submitProjectRoute} {
		mux.HandleFunc(route, l.handleCalculator)
	}
}

type projectVersion struct {
	Email   string `json:"email"`
	Version *int64 `json:"version"`
}

func (l Login) handleCalculator(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	cookie, err := r.Cookie(l.cookie("").Name)
	if err != nil || cookie.Value == "" || l.Service == nil {
		w.WriteHeader(401)
		return
	}
	var input projectVersion
	var source, stdin string
	switch r.Pattern {
	case readProjectRoute:
		var read struct {
			Email string `json:"email"`
		}
		if !l.checkPost(w, r, &read) {
			return
		}
		input.Email = read.Email
	case saveProjectRoute:
		var save struct {
			projectVersion
			Source string `json:"source"`
		}
		if !l.checkPost(w, r, &save) {
			return
		}
		input, source = save.projectVersion, save.Source
	case runProjectRoute:
		var run struct {
			projectVersion
			Input *string `json:"input"`
		}
		if !l.checkPost(w, r, &run) {
			return
		}
		if run.Input == nil || len(*run.Input) > runner.MaxInput {
			w.WriteHeader(400)
			return
		}
		input, stdin = run.projectVersion, *run.Input
	case submitProjectRoute:
		if !l.checkPost(w, r, &input) {
			return
		}
		stdin = progress.CalculatorInput()
	}
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()
	account, err := l.Service.Session(ctx, cookie.Value)
	if errors.Is(err, auth.ErrInvalid) {
		w.WriteHeader(401)
		return
	}
	if err != nil || l.Progress == nil {
		w.WriteHeader(503)
		return
	}
	if input.Email != account.Email {
		w.WriteHeader(403)
		return
	}
	if r.Pattern != readProjectRoute && (input.Version == nil || *input.Version < 0) {
		w.WriteHeader(400)
		return
	}
	if r.Pattern == saveProjectRoute {
		p, err := l.Progress.SaveCalculator(ctx, account.ID, *input.Version, source)
		writeProgress(w, p, err)
		return
	}
	p, err := l.Progress.Calculator(ctx, account.ID)
	if err != nil || r.Pattern == readProjectRoute {
		writeProgress(w, p, err)
		return
	}
	if p.Version != *input.Version {
		w.WriteHeader(409)
		return
	}
	files, err := p.Files()
	if err != nil || !l.runnerEnabled() || l.RunCalculator == nil {
		w.WriteHeader(503)
		return
	}
	cancel()
	result, err := l.RunCalculator(r.Context(), files, stdin)
	if err != nil {
		writeProgress(w, nil, err)
		return
	}
	after, stop := context.WithTimeout(r.Context(), 10*time.Second)
	defer stop()
	if !l.revalidate(after, w, cookie.Value, account.ID) {
		return
	}
	p, err = l.Progress.FinishCalculator(after, account.ID, p.Version, result, r.Pattern == submitProjectRoute)
	// A submitted program can echo test inputs on either stream. Only
	// compiler diagnostics are produced before it has access to stdin.
	if r.Pattern == submitProjectRoute && result.Status != "compile_error" {
		result.Output = ""
	}
	writeProgress(w, struct {
		progress.Project
		runner.Result
	}{p, result}, err)
}

func (l Login) revalidate(ctx context.Context, w http.ResponseWriter, token string, user int64) bool {
	current, err := l.Service.Session(ctx, token)
	if errors.Is(err, auth.ErrInvalid) {
		w.WriteHeader(401)
		return false
	}
	if err != nil || current.ID != user {
		w.WriteHeader(503)
		return false
	}
	return true
}
