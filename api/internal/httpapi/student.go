package httpapi

import (
	"context"
	"errors"
	"net/http"
	"time"

	"github.com/lnked/study/api/internal/auth"
	"github.com/lnked/study/api/internal/progress"
)

const studentPrefix = "POST /api/v1/student/"

func (l Login) registerStudent(mux *http.ServeMux) {
	mux.HandleFunc(workRoute, l.handleWork)
	for _, action := range []string{"read", "note", "delete", "bookmark", "review", "settings", "history"} {
		mux.HandleFunc(studentPrefix+action, l.handleStudent)
	}
}

type owner struct {
	Email string `json:"email"`
}

func (l Login) handleStudent(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	cookie, err := r.Cookie(l.cookie("").Name)
	if err != nil || cookie.Value == "" || l.Service == nil {
		w.WriteHeader(401)
		return
	}
	var read owner
	var note struct {
		owner
		progress.Note
	}
	var del struct {
		owner
		ID int64 `json:"id"`
	}
	var bookmark struct {
		owner
		progress.Bookmark
		Enabled *bool `json:"enabled"`
	}
	var review struct {
		owner
		StageID  string `json:"stageId"`
		Interval int    `json:"interval"`
	}
	var settings struct {
		owner
		progress.Settings
		Revision *int64 `json:"revision"`
	}
	var history struct {
		owner
		Before int64 `json:"before"`
	}
	var body any = &read
	expected := &read
	switch r.Pattern {
	case studentPrefix + "note":
		body, expected = &note, &note.owner
	case studentPrefix + "delete":
		body, expected = &del, &del.owner
	case studentPrefix + "bookmark":
		body, expected = &bookmark, &bookmark.owner
	case studentPrefix + "review":
		body, expected = &review, &review.owner
	case studentPrefix + "settings":
		body, expected = &settings, &settings.owner
	case studentPrefix + "history":
		body, expected = &history, &history.owner
	}
	if !l.checkPost(w, r, body) {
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
	if expected.Email != account.Email {
		w.WriteHeader(403)
		return
	}
	id := account.ID
	switch r.Pattern {
	case studentPrefix + "note":
		err = l.Progress.SaveNote(ctx, id, note.Note)
	case studentPrefix + "delete":
		err = l.Progress.DeleteNote(ctx, id, del.ID)
	case studentPrefix + "bookmark":
		if bookmark.Enabled == nil {
			w.WriteHeader(400)
			return
		}
		err = l.Progress.Bookmark(ctx, id, bookmark.Bookmark, *bookmark.Enabled)
	case studentPrefix + "review":
		err = l.Progress.Review(ctx, id, review.StageID, review.Interval)
	case studentPrefix + "settings":
		if settings.Revision == nil {
			w.WriteHeader(400)
			return
		}
		settings.Settings.Revision = *settings.Revision
		err = l.Progress.SetSettings(ctx, id, settings.Settings)
	case studentPrefix + "history":
		out, err := l.Progress.History(ctx, id, history.Before)
		writeProgress(w, out, err)
		return
	}
	if err != nil {
		writeProgress(w, nil, err)
		return
	}
	out, err := l.Progress.Student(ctx, id)
	writeProgress(w, out, err)
}
