package main

import (
	"database/sql"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sort"
	"testing"

	"github.com/google/go-cmp/cmp"
	"grouchoboy.com/aml/internal/db"
)

func newTestApp(t *testing.T) *application {
	t.Helper()

	conn, err := sql.Open("sqlite", ":memory:?_pragma=foreign_keys(ON)")
	if err != nil {
		t.Fatalf("failed to open test database: %v", err)
	}
	conn.SetMaxOpenConns(1)
	t.Cleanup(func() {
		if err := conn.Close(); err != nil {
			t.Errorf("failed to close test database: %v", err)
		}
	})

	migrations, err := filepath.Glob("migrations/*.up.sql")
	if err != nil {
		t.Fatalf("failed to glob migrations: %v", err)
	}
	sort.Strings(migrations)

	for _, path := range migrations {
		//nolint:gosec // G304: path comes from a fixed migrations glob in test setup
		sqlBytes, err := os.ReadFile(path)
		if err != nil {
			t.Fatalf("failed to read migration %s: %v", path, err)
		}
		if _, err := conn.Exec(string(sqlBytes)); err != nil {
			t.Fatalf("failed to execute migration %s: %v", path, err)
		}
	}

	return &application{
		logger:  slog.New(slog.DiscardHandler),
		db:      conn,
		queries: db.New(conn),
	}
}

func TestHealthcheckHandler(t *testing.T) {
	t.Parallel()

	app := &application{}
	req := httptest.NewRequest(http.MethodGet, "/api/v1/healthcheck", nil)
	rec := httptest.NewRecorder()

	app.routes().ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("status code = %d; want %d", rec.Code, http.StatusOK)
	}
	if got := rec.Header().Get("Content-Type"); got != "application/json" {
		t.Errorf("Content-Type = %q; want %q", got, "application/json")
	}

	want := `{"status":"available"}`
	got := rec.Body.String()
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("body mismatch (-want +got):\n%s", diff)
	}
}
