package main

import (
	"database/sql"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
	"golang.org/x/crypto/bcrypt"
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
		conn.Close()
	})

	migrations, err := filepath.Glob("migrations/*.up.sql")
	if err != nil {
		t.Fatalf("failed to glob migrations: %v", err)
	}
	sort.Strings(migrations)

	for _, path := range migrations {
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

func TestCreateAuthenticationTokenHandler(t *testing.T) {
	app := newTestApp(t)
	passwordHash, err := bcrypt.GenerateFromPassword([]byte("password"), bcrypt.DefaultCost)
	if err != nil {
		t.Fatalf("failed to create password hash: %v", err)
	}
	userID, err := app.queries.CreateUser(t.Context(), db.CreateUserParams{
		Email:        "alice@example.com",
		PasswordHash: string(passwordHash),
	})
	if err != nil {
		t.Fatalf("failed to create test user: %v", err)
	}

	var count int
	err = app.db.QueryRowContext(t.Context(), "SELECT COUNT(*) FROM sessions WHERE user_id = ?", userID).Scan(&count)
	if err != nil {
		t.Fatalf("failed to count user sessions: %v", err)
	}
	if count != 0 {
		t.Fatalf("session count = %d; want 0", count)
	}

	body := strings.NewReader(`{"email":"alice@example.com","password":"password"}`)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/sessions", body)
	rec := httptest.NewRecorder()

	app.routes().ServeHTTP(rec, req)

	if rec.Code != http.StatusCreated {
		t.Errorf("status code = %d; want %d", rec.Code, http.StatusCreated)
	}
	if got := rec.Header().Get("Content-Type"); got != "application/json" {
		t.Errorf("Content-Type = %q; want %q", got, "application/json")
	}

	var got struct {
		Response CreateAuthenticationTokenResponse `json:"response"`
	}
	if err := json.NewDecoder(rec.Body).Decode(&got); err != nil {
		t.Fatalf("failed to decode response body: %v", err)
	}

	if got.Response.AuthenticationToken == "" {
		t.Error("expected non empty authentication_token")
	}

	err = app.db.QueryRowContext(t.Context(), "SELECT COUNT(*) FROM sessions WHERE user_id = ?", userID).Scan(&count)
	if err != nil {
		t.Fatalf("failed to count user sessions: %v", err)
	}
	if count != 1 {
		t.Errorf("session count = %d; want 1", count)
	}
}

func TestCreateAuthenticationTokenHandlerUserNotFound(t *testing.T) {
	app := newTestApp(t)
	body := strings.NewReader(`{"email":"missing@example.com","password":"secret"}`)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/sessions", body)
	rec := httptest.NewRecorder()

	app.routes().ServeHTTP(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Errorf("status code = %d; want %d", rec.Code, http.StatusUnauthorized)
	}
}
