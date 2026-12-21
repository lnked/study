package runner

import (
	"context"
	"encoding/json"
	"io"
	"mime"
	"net/http"
	"strings"
	"sync/atomic"
	"time"
)

const (
	MaxSource = 32 << 10
	MaxOutput = 16 << 10
	queueSize = 2
)

type Request struct {
	Source string `json:"source"`
}

type Result struct {
	Status string `json:"status"`
	Output string `json:"output"`
}

type Execute func(context.Context, string) (Result, error)

func Handler(run func(context.Context, Job) (Result, error)) http.Handler {
	return Pool(1, run)
}
func Pool(workers int, run func(context.Context, Job) (Result, error)) http.Handler {
	if workers < 1 || workers > 2 {
		panic("invalid sandbox worker count")
	}
	slots := make(chan struct{}, queueSize+workers)
	active := make(chan struct{}, workers)
	mux := http.NewServeMux()
	var rejected, failures, completed, timeouts, limited, elapsed atomic.Uint64
	// Only the private Unix socket serves this endpoint. Never record payloads.
	mux.HandleFunc("GET /metrics", func(w http.ResponseWriter, _ *http.Request) {
		busy := len(active)
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]any{"active": busy, "waiting": max(0, len(slots)-busy), "workers": workers, "capacity": queueSize, "rejected": rejected.Load(), "failures": failures.Load(), "completed": completed.Load(), "timeouts": timeouts.Load(), "outputLimited": limited.Load(), "executionMs": elapsed.Load()})
	})
	mux.HandleFunc("POST /run", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		media, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
		if err != nil || media != "application/json" {
			w.WriteHeader(400)
			return
		}
		// Reserve a slot before decoding. A JSON escape takes at most six bytes per source byte.
		select {
		case slots <- struct{}{}:
			defer func() { <-slots }()
		default:
			rejected.Add(1)
			w.WriteHeader(429)
			return
		}
		var in Job
		dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 6*(MaxSource+MaxInput)+128))
		dec.DisallowUnknownFields()
		if dec.Decode(&in) != nil || dec.Decode(new(any)) != io.EOF || !in.valid() {
			w.WriteHeader(400)
			return
		}
		select {
		case active <- struct{}{}:
			defer func() { <-active }()
		case <-r.Context().Done():
			return
		}
		if r.Context().Err() != nil {
			return
		}
		ctx, cancel := context.WithTimeout(r.Context(), 18*time.Second)
		defer cancel()
		started := time.Now()
		result, err := run(ctx, in)
		if err != nil {
			if r.Context().Err() != context.Canceled {
				failures.Add(1)
			}
			w.WriteHeader(503)
			return
		}
		completed.Add(1)
		elapsed.Add(uint64(time.Since(started).Milliseconds()))
		// JSON strings must be valid UTF-8. Bound the encoded text again
		// because replacement characters can expand arbitrary binary output.
		result.Output = strings.ToValidUTF8(result.Output, "�")
		if len(result.Output) > MaxOutput {
			result = Result{Status: "output_limit"}
		}
		switch result.Status {
		case "timeout":
			timeouts.Add(1)
		case "output_limit":
			limited.Add(1)
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(result)
	})
	return mux
}
