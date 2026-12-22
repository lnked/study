package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"go/format"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/lnked/study/api/internal/auth"
	"github.com/lnked/study/api/internal/course"
	"github.com/lnked/study/api/internal/progress"
	"github.com/lnked/study/api/internal/runner"
	"github.com/lnked/study/api/internal/workbench"
)

const workRoute = studentPrefix + "workspace"

type workRequest struct {
	Alternate bool              `json:"alternate"`
	Index     *int              `json:"index"`
	Lesson    string            `json:"lesson"`
	Locale    string            `json:"locale"`
	Edition   *progress.Edition `json:"edition"`
	Answers   []*int            `json:"answers"`

	owner
	progress.WorkKey
	Action   string  `json:"action"`
	Model    *string `json:"model"`
	Logic    *string `json:"logic"`
	Revision int64   `json:"revision"`
	Input    string  `json:"input"`
	Target   int     `json:"target"`
	Confirm  string  `json:"confirm"`
}
type workReply struct {
	Document progress.Document  `json:"document"`
	Project  *workbench.Project `json:"project,omitempty"`
	Result   *runner.Result     `json:"result,omitempty"`
	Checks   []bool             `json:"checks,omitempty"`
}

func (l Login) handleWork(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	var in workRequest
	if !l.checkPost(w, r, &in) {
		return
	}
	account, token, ok := l.workspaceOwner(w, r, in.Email)
	if !ok {
		return
	}
	limit := 10 * time.Second
	if in.Action == "exercise" || in.Action == "studio" {
		limit = 180 * time.Second
	}
	ctx, cancel := context.WithTimeout(r.Context(), limit)
	defer cancel()
	var out any = struct{}{}
	var err error
	admin := l.Dev && l.AdminEmail != "" && l.AdminEmail == in.Email
	switch in.Action {
	case "telegram", "telegram-link", "telegram-unlink":
		out, err = l.Progress.Telegram(ctx, account, l.TelegramID, l.TelegramBot, in.Action)
	case "studio":
		if !admin {
			w.WriteHeader(403)
			return
		}
		out, err = l.publish(ctx, in, token, account)
	case "exercise":
		if in.Logic == nil || in.Index == nil {
			w.WriteHeader(400)
			return
		}
		var x progress.Exercise
		x, err = l.Progress.Exercise(ctx, account, in.Lesson, in.Locale, in.Revision, *in.Index)
		if err == nil {
			out, err = l.gradeExercise(ctx, *in.Logic, x)
		}
	case "supplement":
		out, err = l.Progress.Supplement(ctx, account, in.Lesson, in.Locale, in.Input, in.Revision)
	case "exam":
		out = course.Exam(in.Alternate)
	case "stats":
		data, e := l.Progress.Insights(ctx, account)
		data.Admin = admin
		out, err = data, e
	case "goal":
		err = l.Progress.SetGoal(ctx, account, in.Target)
	case "certificate":
		if review, ok := course.ReviewExam(in.Answers, in.Alternate); !ok {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusUnprocessableEntity)
			json.NewEncoder(w).Encode(map[string]any{"review": review, "next": course.Exam(!in.Alternate)})
			return
		}
		err = l.Progress.Graduate(ctx, account)
	case "erase":
		if in.Confirm != in.Email {
			w.WriteHeader(400)
			return
		}
		err = l.Service.Erase(ctx, token, account, in.Email)
		if err == nil {
			http.SetCookie(w, l.cookie(""))
		}
	case "format":
		if in.Logic == nil || len(*in.Logic) > runner.MaxSource {
			w.WriteHeader(400)
			return
		}
		formatted, e := format.Source([]byte(*in.Logic))
		if e != nil || len(formatted) > runner.MaxSource {
			w.WriteHeader(422)
			return
		}
		out = map[string]string{"source": string(formatted)}
	case "load", "save", "run", "check":
		out, err = l.work(ctx, r.Context(), token, account, in)
	default:
		err = progress.ErrAttempt
	}
	writeProgress(w, out, err)
}

func (l Login) workspaceOwner(w http.ResponseWriter, r *http.Request, email string) (int64, string, bool) {
	c, e := r.Cookie(l.cookie("").Name)
	if e != nil || l.Service == nil || l.Progress == nil {
		w.WriteHeader(401)
		return 0, "", false
	}
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()
	account, err := l.Service.Session(ctx, c.Value)
	if errors.Is(err, auth.ErrInvalid) {
		w.WriteHeader(401)
		return 0, "", false
	}
	if err != nil {
		w.WriteHeader(503)
		return 0, "", false
	}
	if account.Email != email {
		w.WriteHeader(403)
		return 0, "", false
	}
	return account.ID, c.Value, true
}

func (l Login) work(ctx, request context.Context, token string, account int64, in workRequest) (workReply, error) {
	var out workReply
	k := in.WorkKey
	if in.Action != "load" && (in.Logic == nil || k.Stage != "" && k.Task == "" && in.Model == nil) {
		return out, progress.ErrAttempt
	}
	var logic, model string
	if in.Logic != nil {
		logic = *in.Logic
	}
	if in.Model != nil {
		model = *in.Model
	}
	d := progress.Document{Logic: logic, Model: model, Revision: in.Revision}
	if in.Action == "save" {
		saved, err := l.Progress.StoreWorkspace(ctx, account, k, d, false)
		return workReply{Document: saved}, err
	}
	if in.Action == "run" && k.Stage == "" {
		if len(logic) > runner.MaxSource || strings.TrimSpace(logic) == "" || len(in.Input) > runner.MaxInput {
			return out, progress.ErrAttempt
		}
		if !l.runnerEnabled() || l.RunJob == nil {
			return out, errors.New("runner unavailable")
		}
		got, err := l.RunJob(request, runner.Job{Source: logic, Input: in.Input})
		return workReply{Result: &got}, err
	}
	current, err := l.Progress.Workspace(ctx, account, k)
	if err != nil {
		return out, err
	}
	p, project := workbench.Find(k.Stage)
	if in.Action == "load" {
		out.Document = current
		if project && k.Task == "" {
			out.Project = &p
		}
		return out, nil
	}
	if !project || k.Task != "" || (in.Action == "run" && len(in.Input) > runner.MaxInput) || len(logic)+len(model)+len(p.Main) > runner.MaxSource || strings.TrimSpace(logic) == "" {
		return out, progress.ErrAttempt
	}
	if !l.runnerEnabled() || l.RunJob == nil {
		return out, errors.New("runner unavailable")
	}
	job := runner.Job{Source: p.Main, Model: model, Logic: logic, Input: in.Input}
	if in.Action == "check" {
		if current.Revision != d.Revision {
			return out, progress.ErrConflict
		}
		job = p.CheckJob(k.Stage, model, logic)
		if len(job.Source)+len(job.Model)+len(job.Logic) > runner.MaxSource {
			return out, progress.ErrAttempt
		}
	}
	got, err := l.RunJob(request, job)
	if err != nil {
		return out, err
	}
	after, stop := context.WithTimeout(request, 10*time.Second)
	defer stop()
	active, err := l.Service.Session(after, token)
	if err != nil || active.ID != account {
		return out, progress.ErrLocked
	}
	out.Result = &got
	if in.Action == "check" {
		if got.Status == "ok" {
			out.Checks = p.Results(got.Output)
		}
		if got.Status != "compile_error" {
			got.Output = ""
		}
		out.Document, err = l.Progress.StoreWorkspace(after, account, k, d, len(out.Checks) > 0 && !slices.Contains(out.Checks, false))
	}
	return out, err
}
