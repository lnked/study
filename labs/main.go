package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
)

func main() {
	var db repository = newMemory()
	if dsn := os.Getenv("LAB_DATABASE_URL"); dsn != "" {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		pg, closeDB, err := openPostgres(ctx, dsn)
		cancel()
		if err != nil {
			log.Fatal(err)
		}
		defer closeDB()
		db = pg
		log.Print("PostgreSQL: study_ads_lab.ads")
	}
	handler, err := newAPI(os.Getenv("LAB_TOKEN"), db)
	if err != nil {
		log.Fatal(err)
	}
	address := "127.0.0.1:8092"
	// A container has its own network namespace. Only Docker publishes the host port.
	if len(os.Args) == 2 && os.Args[1] == "--container" {
		address = ":8092"
	}
	server := &http.Server{Addr: address, Handler: handler, ReadTimeout: 5 * time.Second, WriteTimeout: 5 * time.Second, IdleTimeout: 30 * time.Second}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	done := make(chan error, 1)
	go func() { done <- server.ListenAndServe() }()
	select {
	case err := <-done:
		if !errors.Is(err, http.ErrServerClosed) {
			log.Fatal(err)
		}
	case <-ctx.Done():
		deadline, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := server.Shutdown(deadline); err != nil {
			log.Fatal(err)
		}
	}
}
