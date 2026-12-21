//go:build memoryonly

package main

import (
	"context"
	"errors"
)

// The offline Docker exercise builds with the standard library only.
func openPostgres(context.Context, string) (repository, func(), error) {
	return nil, nil, errors.New("run the PostgreSQL exercise with go run . outside the offline image")
}
