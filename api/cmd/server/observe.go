package main

import (
	"log/slog"
	"net/http"
)

type observed struct {
	http.ResponseWriter
	code int
}

func (w *observed) WriteHeader(code int) {
	if w.code == 0 {
		w.code = code
	}
	w.ResponseWriter.WriteHeader(code)
}
func (w *observed) Write(data []byte) (int, error) {
	if w.code == 0 {
		w.code = 200
	}
	return w.ResponseWriter.Write(data)
}
func observe(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		out := &observed{ResponseWriter: w}
		next.ServeHTTP(out, r)
		if r.Context().Err() == nil && (out.code >= 500 || out.code == 429) {
			slog.Warn("study request failed", "route", r.Pattern, "status", out.code)
		}
	})
}
