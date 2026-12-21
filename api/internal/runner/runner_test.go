package runner

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func request(ctx context.Context, body string) *http.Request {
	r := httptest.NewRequestWithContext(ctx, "POST", "/run", strings.NewReader(body))
	r.Header.Set("Content-Type", "application/json")
	return r
}

func TestHandler(t *testing.T) {
	h := Handler(func(ctx context.Context, src Job) (Result, error) {
		if src.Source == "failure" {
			return Result{}, unavailable
		}
		return Result{"ok", "hello"}, nil
	})
	for _, tc := range []struct {
		body   string
		status int
	}{
		{"{}", 400}, {`{"source":"a","env":{}}`, 400}, {`{"source":""}`, 400}, {`{"source":"a"}{}`, 400},
		{`{"source":"` + strings.Repeat("a", MaxSource+1) + `"}`, 400},
		{`{"source":"` + strings.Repeat("a", MaxSource) + `"}`, 200},
		{`{"source":"failure"}`, 503},
	} {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, request(t.Context(), tc.body))
		if w.Code != tc.status {
			t.Errorf("status %d want %d", w.Code, tc.status)
		}
		if w.Code == 200 {
			var got Result
			if json.Unmarshal(w.Body.Bytes(), &got) != nil || got != (Result{"ok", "hello"}) {
				t.Fatal("wrong response")
			}
		}
	}
}

func TestQueueCancellation(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	var calls atomic.Int32
	started := make(chan struct{}, 3)
	h := Handler(func(ctx context.Context, _ Job) (Result, error) {
		calls.Add(1)
		started <- struct{}{}
		<-ctx.Done()
		return Result{}, ctx.Err()
	})
	const body = `{"source":"loop"}`
	done := make(chan struct{}, 3)
	launch := func(r *http.Request) { go func() { h.ServeHTTP(httptest.NewRecorder(), r); done <- struct{}{} }() }
	first, stop := context.WithCancel(ctx)
	defer stop()
	launch(request(first, body))
	select {
	case <-started:
	case <-ctx.Done():
		t.Fatal("never started")
	}
	wait, drop := context.WithCancel(ctx)
	defer drop()
	for range queueSize {
		reader, writer := io.Pipe()
		r := request(wait, body)
		r.Body = reader
		launch(r)
		// A pipe write returns only after the handler has reserved a slot.
		if _, err := io.WriteString(writer, body); err != nil {
			t.Fatal(err)
		}
		writer.Close()
	}
	w := httptest.NewRecorder()
	h.ServeHTTP(w, request(ctx, body))
	if w.Code != 429 {
		t.Fatal("expected queue limit")
	}
	drop()
	for range queueSize {
		select {
		case <-done:
		case <-ctx.Done():
			t.Fatal("queue cancellation stalled")
		}
	}
	stop()
	select {
	case <-done:
	case <-ctx.Done():
		t.Fatal("active cancellation stalled")
	}
	metrics := httptest.NewRecorder()
	h.ServeHTTP(metrics, httptest.NewRequest("GET", "/metrics", nil))
	var counters map[string]int
	if json.Unmarshal(metrics.Body.Bytes(), &counters) != nil || counters["failures"] != 0 || counters["rejected"] != 1 {
		t.Fatal(metrics.Body.String())
	}
	if calls.Load() != 1 {
		t.Fatal("cancelled job started")
	}
}

func TestCombinedLimit(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	c := capture{cancel: cancel}
	c.writer(true)(make([]byte, MaxOutput-1))
	c.writer(false)([]byte("x"))
	if c.overflow || ctx.Err() != nil {
		t.Fatal("rejected exact limit")
	}
	c.writer(true)([]byte("z"))
	if !c.overflow || ctx.Err() == nil || c.all.Len() > MaxOutput {
		t.Fatal("uncapped output")
	}
}

func TestNoDocker(t *testing.T) {
	t.Setenv("PATH", t.TempDir())
	if _, err := NewDocker(t.Context()); err == nil {
		t.Fatal("accepted missing docker")
	}
}

func TestIsolationFlags(t *testing.T) {
	d := Docker{image: "sha256:" + strings.Repeat("a", 64), owner: "study.worker=test"}
	args := strings.Join(d.createArgs("study.runner=test"), " ")
	for _, flag := range []string{"--network=none", "--ipc=none", "--ulimit=fsize=67108864:67108864", "--ulimit=nofile=256:256", "--user=65532:65532", "--read-only", "--cap-drop=ALL", "--security-opt=no-new-privileges", "--pids-limit=64", "--memory=512m", "--memory-swap=512m", "--cpus=1", "--pull=never", "--rm", "--log-driver=none", "--tmpfs=/work:rw,exec,nosuid,nodev,size=128m", "sha256:"} {
		if !strings.Contains(args, flag) {
			t.Errorf("missing %s", flag)
		}
	}
}

func TestInvalidUTF8Output(t *testing.T) {
	h := Handler(func(context.Context, Job) (Result, error) {
		return Result{"ok", strings.Repeat("x\xff", MaxOutput/2)}, nil
	})
	w := httptest.NewRecorder()
	h.ServeHTTP(w, request(t.Context(), `{"source":"binary"}`))
	var got Result
	if json.Unmarshal(w.Body.Bytes(), &got) != nil || got.Status != "output_limit" || got.Output != "" {
		t.Fatal("unbounded UTF-8 replacement")
	}
}

func TestRejectInvalidWorkers(t *testing.T) {
	for _, workers := range []int{0, 3} {
		func() {
			defer func() {
				if recover() == nil {
					t.Errorf("accepted %d workers", workers)
				}
			}()
			Pool(workers, nil)
		}()
	}
}

func TestPrivateMetrics(t *testing.T) {
	h := Handler(func(_ context.Context, j Job) (Result, error) {
		if j.Source == "fail" {
			return Result{}, unavailable
		}
		if j.Source == "timeout" || j.Source == "output_limit" {
			return Result{Status: j.Source}, nil
		}
		return Result{"ok", "private"}, nil
	})
	for _, body := range []string{`{"source":"private"}`, `{"source":"fail"}`, `{"source":"timeout"}`, `{"source":"output_limit"}`} {
		h.ServeHTTP(httptest.NewRecorder(), request(t.Context(), body))
	}
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest("GET", "/metrics", nil))
	var m map[string]int
	if json.Unmarshal(w.Body.Bytes(), &m) != nil || m["completed"] != 3 || m["timeouts"] != 1 || m["outputLimited"] != 1 || m["failures"] != 1 || m["active"] != 0 || m["waiting"] != 0 || m["workers"] != 1 || len(m) != 10 {
		t.Fatal(w.Body.String())
	}
}

func TestTwoWorkers(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 3*time.Second)
	defer cancel()
	started := make(chan bool, 2)
	done := make(chan int, 2)
	h := Pool(2, func(ctx context.Context, j Job) (Result, error) {
		started <- true
		<-ctx.Done()
		return Result{}, ctx.Err()
	})
	for range 2 {
		go func() {
			w := httptest.NewRecorder()
			h.ServeHTTP(w, request(ctx, `{"source":"main","input":"a"}`))
			done <- w.Code
		}()
	}
	for range 2 {
		select {
		case <-started:
		case <-ctx.Done():
			t.Fatal("not concurrent")
		}
	}
	cancel()
	for range 2 {
		<-done
	}
}
