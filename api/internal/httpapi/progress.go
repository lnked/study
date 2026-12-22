package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/lnked/study/api/internal/auth"
	"github.com/lnked/study/api/internal/course"
	"github.com/lnked/study/api/internal/progress"
	"github.com/lnked/study/api/internal/runner"
	"github.com/lnked/study/api/internal/runnerclient"
)

const (
	draftRoute     = "POST /api/v1/lessons/{id}/draft/read"
	saveDraftRoute = "POST /api/v1/lessons/{id}/draft"
	helpRoute      = "POST /api/v1/lessons/{id}/help"
	runRoute       = "POST /api/v1/lessons/{id}/run"
	checkRoute     = "POST /api/v1/lessons/{id}/check"
	mapRoute       = "GET /api/v1/progress"
	readRoute      = "GET /api/v1/lessons/{id}"
	openRoute      = "POST /api/v1/lessons/{id}/open"
	practiceRoute  = "POST /api/v1/lessons/{id}/practice"
	completeRoute  = "POST /api/v1/lessons/{id}/complete"
)

func (l Login) registerProgress(mux *http.ServeMux) {
	l.registerStudent(mux)
	l.registerAssessment(mux)
	l.registerCalculator(mux)
	for _, route := range []string{mapRoute, readRoute, openRoute, completeRoute, practiceRoute, runRoute, checkRoute, draftRoute, saveDraftRoute, helpRoute} {
		mux.HandleFunc(route, l.handleProgress)
	}
}

func (l Login) handleProgress(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	cookie, err := r.Cookie(l.cookie("").Name)
	if err != nil || cookie.Value == "" || l.Service == nil {
		w.WriteHeader(401)
		return
	}
	var practice struct {
		Choice *int `json:"choice"`
	}
	var program runner.Request
	var check struct {
		Email string `json:"email"`
		runner.Request
	}
	var read struct {
		Email string `json:"email"`
	}
	var draft struct {
		Email   string  `json:"email"`
		Source  *string `json:"source"`
		Version *int64  `json:"version"`
	}
	var help struct {
		Email string `json:"email"`
		Level int    `json:"level"`
	}
	var email *string
	var input any = &struct{}{}
	switch r.Pattern {
	case practiceRoute:
		input = &practice
	case runRoute:
		input = &program
	case checkRoute:
		input, email = &check, &check.Email
	case draftRoute, openRoute, completeRoute:
		input, email = &read, &read.Email
	case saveDraftRoute:
		input, email = &draft, &draft.Email
	case helpRoute:
		input, email = &help, &help.Email
	}
	if !l.checkPost(w, r, input) {
		return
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
	// Do not apply a queued edit from another account after a session change.
	if email != nil && *email != account.Email {
		w.WriteHeader(403)
		return
	}
	var out any
	id := r.PathValue("id")
	switch r.Pattern {
	case draftRoute:
		out, err = l.Progress.Draft(ctx, account.ID, id)
	case saveDraftRoute:
		if draft.Source == nil || draft.Version == nil || *draft.Version < 0 || len(*draft.Source) > runner.MaxSource {
			w.WriteHeader(400)
			return
		}
		out, err = l.Progress.SaveDraft(ctx, account.ID, id, progress.Draft{Source: *draft.Source, Version: *draft.Version})
	case helpRoute:
		var text string
		text, err = l.Progress.Help(ctx, account.ID, id, help.Level)
		if err == nil {
			text = course.LessonHint(id, help.Level, r.Header.Get("X-Study-Locale"), text)
		}
		out = map[string]string{"text": text}
	case mapRoute:
		out, err = l.Progress.Map(ctx, account.ID)
	case readRoute:
		out, err = l.Progress.Read(ctx, account.ID, id)
	case openRoute:
		out, err = l.Progress.Open(ctx, account.ID, id)
	case runRoute, checkRoute:
		if r.Pattern == checkRoute {
			program = check.Request
		}
		var lesson progress.Lesson
		lesson, err = l.Progress.Read(ctx, account.ID, id)
		if err == nil {
			if len(program.Source) > runner.MaxSource || strings.TrimSpace(program.Source) == "" {
				w.WriteHeader(400)
				return
			}
			if !l.runnerEnabled() || l.Run == nil {
				w.WriteHeader(503)
				return
			}
			// The worker has its own queue and deadline. Forward disconnects from the
			// original request without extending the ten-second database deadline.
			var result runner.Result
			result, err = l.Run(r.Context(), program.Source)
			if err == nil {
				out = result
				if r.Pattern == checkRoute {
					after, stop := context.WithTimeout(r.Context(), 10*time.Second)
					defer stop()
					if !l.revalidate(after, w, cookie.Value, account.ID) {
						return
					}
					steps := lesson.Walkthrough.Steps
					expected := steps[len(steps)-1].Output
					correct := result.Status == "ok" && result.Output == expected
					err = l.Progress.RecordCheck(after, account.ID, id, program.Source, result.Status, correct)
					if result.Status == "ok" {
						out = struct {
							Status   string `json:"status"`
							Correct  bool   `json:"correct"`
							Input    string `json:"input"`
							Expected string `json:"expected"`
							Output   string `json:"output"`
						}{Status: "ok", Correct: correct, Input: "", Expected: expected, Output: result.Output}
					}
				}
			}
		}
	case practiceRoute:
		var lesson progress.Lesson
		lesson, err = l.Progress.Read(ctx, account.ID, id)
		if err == nil {
			if practice.Choice == nil {
				w.WriteHeader(400)
				return
			}
			out, err = lesson.Walkthrough.Exercise.Check(*practice.Choice)
		}
	case completeRoute:
		err = l.Progress.Complete(ctx, account.ID, id)
	}
	writeProgress(w, out, err)
}

func writeProgress(w http.ResponseWriter, out any, err error) {
	switch {
	case errors.Is(err, runnerclient.ErrBusy):
		w.WriteHeader(http.StatusTooManyRequests)
	case errors.Is(err, progress.ErrConflict):
		w.WriteHeader(http.StatusConflict)
	case errors.Is(err, progress.ErrProjectSource), errors.Is(err, progress.ErrAttempt), errors.Is(err, progress.ErrLevel), errors.Is(err, course.ErrChoice):
		w.WriteHeader(400)
	case errors.Is(err, progress.ErrLocked):
		w.WriteHeader(403)
	case errors.Is(err, progress.ErrUnknown):
		w.WriteHeader(404)
	case err != nil:
		w.WriteHeader(503)
	case out == nil:
		w.WriteHeader(204)
	default:
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(out)
	}
}
