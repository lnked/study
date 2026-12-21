package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"sync"
	"time"
)

// Download fetches a batch from a local fixture. No proxy or redirects.
// The first failure cancels the other workers; callers never receive partial data.
func Download(ctx context.Context, urls []string) ([][]byte, error) {
	if len(urls) > 32 {
		return nil, errors.New("at most 32 files")
	}
	ctx, cancel := context.WithCancelCause(ctx)
	defer cancel(nil)
	client := &http.Client{
		Timeout:       5 * time.Second,
		Transport:     &http.Transport{},
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}
	defer client.CloseIdleConnections()
	jobs := make(chan int, len(urls))
	for i := range urls {
		jobs <- i
	}
	close(jobs)
	result := make([][]byte, len(urls))
	var group sync.WaitGroup
	for range min(3, len(urls)) {
		group.Go(func() {
			for i := range jobs {
				if ctx.Err() != nil {
					return
				}
				data, err := fetch(ctx, client, urls[i])
				if err != nil {
					cancel(err)
					return
				}
				result[i] = data
			}
		})
	}
	group.Wait()
	if err := context.Cause(ctx); err != nil {
		return nil, err
	}
	return result, nil
}

func fetch(ctx context.Context, client *http.Client, raw string) ([]byte, error) {
	u, err := url.Parse(raw)
	if err != nil || u.Scheme != "http" || u.Hostname() != "127.0.0.1" || u.User != nil || u.Port() == "" {
		return nil, errors.New("expected local HTTP fixture")
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, raw, nil)
	if err != nil {
		return nil, err
	}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	const limit = 64 << 10
	data, err := io.ReadAll(io.LimitReader(resp.Body, limit+1))
	if len(data) > limit {
		return nil, errors.New("file exceeds 64 KiB")
	}
	return data, err
}
