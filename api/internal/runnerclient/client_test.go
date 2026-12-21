package runnerclient

import (
	"context"
	"encoding/json"
	"errors"
	"net"
	"net/http"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/lnked/study/api/internal/runner"
)

func testClient(t *testing.T, handler http.HandlerFunc) *Client {
	t.Helper()
	dir, err := os.MkdirTemp("", "study-")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.RemoveAll(dir) })
	socket := dir + "/r"
	ln, err := net.Listen("unix", socket)
	if err != nil {
		t.Fatal(err)
	}
	srv := &http.Server{Handler: handler}
	go srv.Serve(ln)
	t.Cleanup(func() { srv.Close() })
	c, err := New(socket)
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func TestWorkerBoundary(t *testing.T) {
	c := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		var in map[string]string
		if json.NewDecoder(r.Body).Decode(&in) != nil || len(in) != 1 || in["source"] == "" || r.Method != "POST" || r.URL.Path != "/run" || r.Header.Get("Cookie") != "" {
			t.Error("runner must receive only the source")
		}
		switch in["source"] {
		case "busy":
			w.WriteHeader(429)
		case "missing":
			w.WriteHeader(503)
		case "redirect":
			http.Redirect(w, r, "http://other/run", 307)
		case "invalid":
			w.Write([]byte(`{"status":"other"}`))
		case "large":
			json.NewEncoder(w).Encode(runner.Result{Status: "ok", Output: strings.Repeat("x", runner.MaxOutput+1)})
		default:
			json.NewEncoder(w).Encode(runner.Result{Status: "ok", Output: "hello\n"})
		}
	})
	got, err := c.Run(t.Context(), "package main")
	if err != nil || got.Output != "hello\n" {
		t.Fatal("valid response failed")
	}
	for _, input := range []string{"busy", "missing", "redirect", "invalid", "large"} {
		want := ErrUnavailable
		if input == "busy" {
			want = ErrBusy
		}
		if _, err := c.Run(t.Context(), input); !errors.Is(err, want) {
			t.Errorf("%s unexpected result: %v", input, err)
		}
	}
	if _, err := New("relative"); err == nil {
		t.Error("relative socket accepted")
	}
	closed, _ := New("/nonexistent/study/runner.sock")
	if _, err := closed.Run(t.Context(), "noop"); !errors.Is(err, ErrUnavailable) {
		t.Error("missing socket accepted")
	}
}

func TestCancelDisconnects(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 3*time.Second)
	defer cancel()
	disconnected := make(chan struct{})
	c := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		var in runner.Request
		if json.NewDecoder(r.Body).Decode(&in) != nil {
			t.Error("missing input")
		}
		cancel()
		<-r.Context().Done()
		close(disconnected)
	})
	c.Run(ctx, "noop")
	select {
	case <-disconnected:
	case <-time.After(2 * time.Second):
		t.Fatal("worker still connected")
	}
}

func TestCalculatorBoundary(t *testing.T) {
	h := runner.Handler(func(_ context.Context, job runner.Job) (runner.Result, error) {
		if job.Source != "" || job.Input != "2 + 3" || job.Calculator == nil || job.Calculator.Calc != "example" || job.Calculator.Parse != "parse" {
			t.Error("wrong project job")
		}
		return runner.Result{Status: "ok", Output: "5\n"}, nil
	})
	c := testClient(t, h.ServeHTTP)
	got, err := c.RunCalculator(t.Context(), runner.Files{Calc: "example", Parse: "parse"}, "2 + 3")
	if err != nil || got.Output != "5\n" {
		t.Fatal("calculator job failed")
	}
}
