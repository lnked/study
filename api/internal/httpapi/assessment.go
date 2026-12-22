package httpapi

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/lnked/study/api/internal/auth"
	"github.com/lnked/study/api/internal/course"
	"github.com/lnked/study/api/internal/grading"
	"github.com/lnked/study/api/internal/progress"
	"github.com/lnked/study/api/internal/runner"
)

const (
	assessmentPath  = "/api/v1/stages/{id}/assessment"
	assessmentRoute = "GET " + assessmentPath
	submitRoute     = "POST " + assessmentPath + "/submit"
	assessHelpRoute = "POST " + assessmentPath + "/help"
	retryRoute      = "POST " + assessmentPath + "/retry"
)

func (l Login) registerAssessment(mux *http.ServeMux) {
	for _, route := range []string{assessmentRoute, submitRoute, assessHelpRoute, retryRoute} {
		mux.HandleFunc(route, l.handleAssessment)
	}
}

type assessmentReply struct {
	Checks     *grading.Checks     `json:"checks,omitempty"`
	Assessment progress.Assessment `json:"assessment"`
	Status     string              `json:"status,omitempty"`
	Output     *string             `json:"output,omitempty"`
	Correct    *bool               `json:"correct,omitempty"`
	Text       string              `json:"text,omitempty"`
}

type taskInput struct {
	Email string `json:"email"`
	progress.Attempt
}

func (l Login) handleAssessment(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	cookie, err := r.Cookie(l.cookie("").Name)
	if err != nil || cookie.Value == "" || l.Service == nil {
		w.WriteHeader(401)
		return
	}
	var input taskInput
	var submit struct {
		taskInput
		Source string `json:"source"`
	}
	var help struct {
		taskInput
		Level int `json:"level"`
	}
	switch r.Pattern {
	case submitRoute:
		if !l.checkPost(w, r, &submit) {
			return
		}
		input = submit.taskInput
	case assessHelpRoute:
		if !l.checkPost(w, r, &help) {
			return
		}
		input = help.taskInput
	case retryRoute:
		if !l.checkPost(w, r, &input) {
			return
		}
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
	stage := r.PathValue("id")
	locale := r.Header.Get("X-Study-Locale")
	if r.Pattern == assessmentRoute {
		var assessment progress.Assessment
		assessment, err = l.Progress.Assessment(ctx, account.ID, stage)
		assessment.Localize(locale)
		writeProgress(w, assessment, err)
		return
	}
	if input.Email != account.Email {
		w.WriteHeader(403)
		return
	}
	if input.TaskID == "" || input.Variant < 1 {
		w.WriteHeader(400)
		return
	}
	var reply assessmentReply
	switch r.Pattern {
	case assessHelpRoute:
		reply.Assessment, reply.Text, err = l.Progress.AssessmentHelp(ctx, account.ID, stage, input.Attempt, help.Level)
	case retryRoute:
		reply.Assessment, err = l.Progress.Retry(ctx, account.ID, stage, input.Attempt)
	case submitRoute:
		if len(submit.Source) > runner.MaxSource || strings.TrimSpace(submit.Source) == "" {
			w.WriteHeader(400)
			return
		}
		var assessment progress.Assessment
		assessment, err = l.Progress.Assessment(ctx, account.ID, stage)
		if err == nil {
			err = assessment.CheckAttempt(input.Attempt)
		}
		if err != nil {
			writeProgress(w, nil, err)
			return
		}
		if !l.runnerEnabled() || l.Run == nil {
			w.WriteHeader(503)
			return
		}
		// No transaction spans the queue or execution. Recheck session and
		// variant after the worker returns, with a fresh database deadline.
		cancel()
		grade, runErr := grading.Evaluate(r.Context(), l.Run, stage, input.TaskID, input.Variant, submit.Source)
		if runErr != nil {
			writeProgress(w, nil, runErr)
			return
		}
		after, stop := context.WithTimeout(r.Context(), 10*time.Second)
		defer stop()
		if !l.revalidate(after, w, cookie.Value, account.ID) {
			return
		}
		var correct bool
		reply.Assessment, correct, err = l.Progress.Submit(after, account.ID, stage, input.Attempt, submit.Source, grade)
		reply.Checks = grade.Checks
		result := grade.Public
		reply.Status = result.Status
		reply.Output = &result.Output
		if result.Status == "ok" {
			reply.Correct = &correct
		}
	}
	if err == nil {
		reply.Assessment.Localize(locale)
		if r.Pattern == assessHelpRoute && help.Level < 4 {
			reply.Text = course.AssessmentHint(locale, reply.Text)
		}
		if reply.Checks != nil {
			reply.Checks.Hint = course.AssessmentText(locale, reply.Checks.Hint)
		}
	}
	writeProgress(w, reply, err)
}
