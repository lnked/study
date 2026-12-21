package main

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestDownload(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/file/", func(w http.ResponseWriter, r *http.Request) { io.WriteString(w, r.URL.Path) })
	mux.HandleFunc("/large", func(w http.ResponseWriter, r *http.Request) { io.WriteString(w, strings.Repeat("a", 65537)) })
	mux.Handle("/redirect", http.RedirectHandler("/file/1", 302))
	server := httptest.NewServer(mux)
	defer server.Close()
	files, err := Download(t.Context(), []string{server.URL + "/file/2", server.URL + "/file/1"})
	if err != nil || len(files) != 2 || string(files[0]) != "/file/2" || string(files[1]) != "/file/1" {
		t.Fatal("wrong order", err)
	}
	for _, bad := range []string{server.URL + "/large", server.URL + "/missing", server.URL + "/redirect", "http://outside.invalid:80"} {
		if files, err := Download(t.Context(), []string{bad}); err == nil || files != nil {
			t.Fatal("invalid response accepted")
		}
	}
}

func TestDownloadCancellation(t *testing.T) {
	for _, fail := range []bool{false, true} {
		started := make(chan struct{})
		stopped := make(chan struct{})
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path == "/fail" {
				select {
				case <-started:
					w.WriteHeader(503)
				case <-r.Context().Done():
				}
				return
			}
			close(started)
			<-r.Context().Done()
			close(stopped)
		}))
		defer server.Close()
		ctx, cancel := context.WithTimeout(t.Context(), 3*time.Second)
		defer cancel()
		urls := []string{server.URL + "/slow"}
		if fail {
			urls = append(urls, server.URL+"/fail")
		} else {
			go func() {
				select {
				case <-started:
					cancel()
				case <-ctx.Done():
				}
			}()
		}
		files, err := Download(ctx, urls)
		if files != nil || err == nil || fail && err.Error() != "HTTP 503" || !fail && !errors.Is(err, context.Canceled) {
			t.Fatal("wrong cancellation cause", err)
		}
		select {
		case <-stopped:
		case <-time.After(time.Second):
			t.Fatal("server did not observe cancellation")
		}
	}
}
