// Package runnerclient speaks only to the local sandbox service. It never
// compiles, stores, or executes submitted programs in the API process.
package runnerclient

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net"
	"net/http"
	"path/filepath"
	"time"

	"github.com/lnked/study/api/internal/runner"
)

var (
	ErrBusy        = errors.New("runner busy")
	ErrUnavailable = errors.New("runner unavailable")
)

type Client struct{ http *http.Client }

func New(socket string) (*Client, error) {
	if !filepath.IsAbs(socket) {
		return nil, ErrUnavailable
	}
	transport := &http.Transport{
		DialContext: func(ctx context.Context, _, _ string) (net.Conn, error) {
			return (&net.Dialer{Timeout: time.Second}).DialContext(ctx, "unix", socket)
		},
		DisableCompression: true,
		DisableKeepAlives:  true,
	}
	return &Client{http: &http.Client{
		Transport: transport, Timeout: 70 * time.Second,
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}}, nil
}

func (c *Client) Run(ctx context.Context, source string) (runner.Result, error) {
	return c.execute(ctx, runner.Job{Source: source})
}

func (c *Client) RunCalculator(ctx context.Context, files runner.Files, input string) (runner.Result, error) {
	return c.execute(ctx, runner.Job{Calculator: &files, Input: input})
}

func (c *Client) RunJob(ctx context.Context, job runner.Job) (runner.Result, error) {
	return c.execute(ctx, job)
}
func (c *Client) execute(ctx context.Context, job runner.Job) (runner.Result, error) {
	body, err := json.Marshal(job)
	if err != nil {
		return runner.Result{}, ErrUnavailable
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, "http://runner/run", bytes.NewReader(body))
	if err != nil {
		return runner.Result{}, ErrUnavailable
	}
	req.Header.Set("Content-Type", "application/json")
	response, err := c.http.Do(req)
	if err != nil {
		return runner.Result{}, ErrUnavailable
	}
	defer response.Body.Close()
	if response.StatusCode == http.StatusTooManyRequests {
		return runner.Result{}, ErrBusy
	}
	if response.StatusCode != http.StatusOK {
		return runner.Result{}, ErrUnavailable
	}
	const maxJSON = 6*runner.MaxOutput + 128
	data, err := io.ReadAll(io.LimitReader(response.Body, maxJSON+1))
	var result runner.Result
	if err != nil || len(data) > maxJSON || json.Unmarshal(data, &result) != nil || len(result.Output) > runner.MaxOutput {
		return runner.Result{}, ErrUnavailable
	}
	switch result.Status {
	case "ok", "compile_error", "runtime_error", "timeout", "output_limit":
		return result, nil
	default:
		return runner.Result{}, ErrUnavailable
	}
}
