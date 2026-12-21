package main

import (
	"context"
	"errors"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

	"github.com/lnked/study/api/internal/runner"
)

func main() {
	if err := serve(); err != nil {
		log.Fatal(err)
	}
}

func listen(path string) (*net.UnixListener, error) {
	if !filepath.IsAbs(path) {
		return nil, errors.New("STUDY_RUNNER_SOCKET must be an absolute path")
	}
	// Bind directly; an existing file or socket is never removed.
	previous := syscall.Umask(0177)
	ln, err := net.ListenUnix("unix", &net.UnixAddr{Name: path, Net: "unix"})
	syscall.Umask(previous)
	if err != nil {
		return nil, err
	}
	ln.SetUnlinkOnClose(false)
	return ln, nil
}

func serve() error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	startup, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	docker, err := runner.NewDocker(startup)
	if err != nil {
		return err
	}
	defer docker.Close()
	path := os.Getenv("STUDY_RUNNER_SOCKET")
	ln, err := listen(path)
	if err != nil {
		return err
	}
	defer ln.Close()
	info, err := os.Lstat(path)
	if err != nil || info.Mode()&os.ModeSocket == 0 || info.Mode().Perm() != 0600 {
		return errors.New("unsafe runner socket permissions")
	}
	defer func() {
		if current, err := os.Lstat(path); err == nil && os.SameFile(info, current) {
			os.Remove(path)
		}
	}()
	workers := 1
	switch os.Getenv("STUDY_WORKERS") {
	case "", "1":
	case "2":
		workers = 2
	default:
		return errors.New("STUDY_WORKERS must be 1 or 2")
	}
	srv := &http.Server{
		Handler:     runner.Pool(workers, docker.Run),
		BaseContext: func(net.Listener) context.Context { return ctx },
		ReadTimeout: 5 * time.Second, WriteTimeout: 75 * time.Second, IdleTimeout: 15 * time.Second, MaxHeaderBytes: 8192,
	}
	done := make(chan error, 1)
	go func() { done <- srv.Serve(ln) }()
	select {
	case err := <-done:
		return err
	case <-ctx.Done():
		shutdown, cancel := context.WithTimeout(context.Background(), 13*time.Second)
		defer cancel()
		return srv.Shutdown(shutdown)
	}
}
