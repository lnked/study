//go:build !memoryonly

package main

import (
	"context"
	"crypto/rand"
	"errors"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

func TestLocalConfig(t *testing.T) {
	for _, dsn := range []string{"postgres://192.0.2.1/lab?sslmode=disable", "postgres://127.0.0.1/lab?host=192.0.2.1&sslmode=disable", "postgres://127.0.0.1/lab?sslmode=disable&search_path=public", "host=127.0.0.1 dbname=other", "postgres://localhost/lab?sslmode=disable"} {
		if _, err := localConfig(dsn); err == nil {
			t.Fatal("accepted unsafe database configuration")
		}
	}
}

// Create the schema without IF NOT EXISTS. Cleanup is registered only after
// successful creation, so a collision can never remove someone else's schema.
func testSchema(t *testing.T) (*pgxpool.Pool, string) {
	t.Helper()
	dsn := os.Getenv("LAB_TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("set LAB_TEST_DATABASE_URL to test local PostgreSQL")
	}
	cfg, err := localConfig(dsn)
	if err != nil {
		t.Fatal(err)
	}
	pool, err := pgxpool.NewWithConfig(t.Context(), cfg)
	if err != nil {
		t.Fatal("cannot create test pool")
	}
	t.Cleanup(pool.Close)
	name := "ads_test_" + strings.ToLower(rand.Text())
	schema := pgx.Identifier{name}.Sanitize()
	if _, err := pool.Exec(t.Context(), "CREATE SCHEMA "+schema); err != nil {
		t.Fatal("cannot create temporary lab schema")
	}
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if _, err := pool.Exec(ctx, "DROP SCHEMA "+schema+" CASCADE"); err != nil {
			t.Error("could not remove lab test schema")
		}
	})
	return pool, name
}

func testStore(t *testing.T, pool *pgxpool.Pool, schema string) *postgres {
	t.Helper()
	db, err := prepare(t.Context(), pool, schema)
	if err != nil {
		t.Fatal("could not initialize test storage")
	}
	return db
}

func TestPostgresAPI(t *testing.T) {
	pool, schema := testSchema(t)
	handler, err := newAPI("test-only", testStore(t, pool, schema))
	if err != nil {
		t.Fatal(err)
	}
	checkAPI(t, handler)
}

func TestPostgresConcurrentWrites(t *testing.T) {
	pool, schema := testSchema(t)
	handler, err := newAPI("token", testStore(t, pool, schema))
	if err != nil {
		t.Fatal(err)
	}
	checkConcurrent(t, handler)
}

func TestPostgresPersistence(t *testing.T) {
	pool, schema := testSchema(t)
	db := testStore(t, pool, schema)
	ctx := t.Context()
	ad, err := db.Insert(ctx, Ad{Title: "Часы 'Рассвет'", Price: 8})
	if err != nil {
		t.Fatal("insert failed")
	}
	// Open a second pool. Neither an in-memory cache nor an uncommitted row is visible here.
	second, err := pgxpool.NewWithConfig(ctx, pool.Config())
	if err != nil {
		t.Fatal("second pool failed")
	}
	defer second.Close()
	reopened := testStore(t, second, schema)
	if got, err := reopened.Read(ctx, ad.ID); err != nil || got != ad {
		t.Fatal("ad not persisted")
	}
	other, name := testSchema(t)
	isolated := testStore(t, other, name)
	if _, err := isolated.Read(ctx, ad.ID); !errors.Is(err, errMissing) {
		t.Fatal("data leaked between schemas")
	}
	if _, err := db.Insert(ctx, Ad{Title: "Ошибка", Price: -1}); err == nil {
		t.Fatal("negative price bypassed SQL constraint")
	}
	if rows, err := db.List(ctx); err != nil || len(rows) != 1 {
		t.Fatal("failed insert changed data")
	}
	if err := reopened.Delete(ctx, ad.ID); err != nil {
		t.Fatal("delete failed")
	}
	if _, err := db.Read(ctx, ad.ID); !errors.Is(err, errMissing) {
		t.Fatal("deleted ad visible")
	}
}

func TestPostgresFailure(t *testing.T) {
	pool, schema := testSchema(t)
	db := testStore(t, pool, schema)
	handler, err := newAPI("token", db)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(t.Context(), "DROP TABLE "+db.table); err != nil {
		t.Fatal("cannot simulate missing table")
	}
	for _, endpoint := range []string{"GET /ads", "GET /ads/1", "DELETE /ads/1", "POST /ads"} {
		method, path, _ := strings.Cut(endpoint, " ")
		r := httptest.NewRequest(method, path, strings.NewReader(`{"title":"Тест","price":1}`))
		r.Header.Set("Authorization", "Bearer token")
		r.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, r)
		if w.Code != 503 || w.Body.Len() != 0 {
			t.Errorf("%s: expected empty 503", endpoint)
		}
	}
}
