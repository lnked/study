package main

import (
	"bytes"
	"context"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestObserve(t *testing.T) {
	var log bytes.Buffer
	old := slog.Default()
	slog.SetDefault(slog.New(slog.NewJSONHandler(&log, nil)))
	t.Cleanup(func() { slog.SetDefault(old) })
	for _, tc := range []struct {
		status       int
		cancel, warn bool
	}{{200, false, false}, {401, false, false}, {429, false, true}, {503, false, true}, {503, true, false}} {
		log.Reset()
		mux := http.NewServeMux()
		mux.HandleFunc("POST /lessons/{id}", func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(tc.status) })
		ctx, cancel := context.WithCancel(t.Context())
		if tc.cancel {
			cancel()
		}
		req := httptest.NewRequestWithContext(ctx, "POST", "/lessons/private?secret=private", strings.NewReader("private"))
		rec := httptest.NewRecorder()
		observe(mux).ServeHTTP(rec, req)
		cancel()
		if rec.Code != tc.status || strings.Contains(log.String(), "private") || strings.Contains(log.String(), "POST /lessons/{id}") != tc.warn {
			t.Fatal(tc, log.String())
		}
	}
}
