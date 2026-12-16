package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"
	"grouchoboy.com/aml/internal/db"
)

func TestListLinksHandlerUnauthenticated(t *testing.T) {
	t.Parallel()

	app := newTestApp(t)
	req := httptest.NewRequest(http.MethodGet, "/api/v1/links", nil)
	rec := httptest.NewRecorder()

	app.routes().ServeHTTP(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Errorf("status code = %d; want %d", rec.Code, http.StatusUnauthorized)
	}
}

func TestListLinksHandlerAuthenticated(t *testing.T) {
	t.Parallel()

	app := newTestApp(t)

	userID, err := app.queries.CreateUser(t.Context(), db.CreateUserParams{
		Email:        "alice@example.com",
		PasswordHash: "hashed-password",
	})
	if err != nil {
		t.Fatalf("failed to create test user: %v", err)
	}

	token, err := app.createSessionToken(t.Context(), userID, time.Now().UTC().Add(time.Hour))
	if err != nil {
		t.Fatalf("failed to create session token: %v", err)
	}

	req := httptest.NewRequest(http.MethodGet, "/api/v1/links", nil)
	//nolint:gosec // G124: test request cookie, not a Set-Cookie response
	req.AddCookie(&http.Cookie{Name: "session_token", Value: token})
	rec := httptest.NewRecorder()

	app.routes().ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("status code = %d; want %d", rec.Code, http.StatusOK)
	}
	if got := rec.Header().Get("Content-Type"); got != "application/json" {
		t.Errorf("Content-Type = %q; want %q", got, "application/json")
	}

	var got struct {
		Links []any `json:"links"`
	}
	if err := json.NewDecoder(rec.Body).Decode(&got); err != nil {
		t.Fatalf("failed to decode response body: %v", err)
	}

	if got.Links == nil {
		t.Fatal("links = nil; want empty slice []")
	}
	want := []any{}
	if diff := cmp.Diff(want, got.Links); diff != "" {
		t.Errorf("links mismatch (-want +got):\n%s", diff)
	}
}

func insertTestLink(t *testing.T, app *application, userID int64, url, createdAt string) int64 {
	t.Helper()

	res, err := app.db.ExecContext(
		t.Context(),
		`INSERT INTO links (user_id, url, created_at) VALUES (?, ?, ?)`,
		userID,
		url,
		createdAt,
	)
	if err != nil {
		t.Fatalf("failed to insert test link: %v", err)
	}

	id, err := res.LastInsertId()
	if err != nil {
		t.Fatalf("failed to get inserted link id: %v", err)
	}
	return id
}

func TestListLinksHandlerReturnsOrderedUserLinks(t *testing.T) {
	t.Parallel()

	app := newTestApp(t)

	aliceID, err := app.queries.CreateUser(t.Context(), db.CreateUserParams{
		Email:        "alice@example.com",
		PasswordHash: "hashed-password",
	})
	if err != nil {
		t.Fatalf("failed to create alice: %v", err)
	}

	bobID, err := app.queries.CreateUser(t.Context(), db.CreateUserParams{
		Email:        "bob@example.com",
		PasswordHash: "hashed-password",
	})
	if err != nil {
		t.Fatalf("failed to create bob: %v", err)
	}

	oldestID := insertTestLink(t, app, aliceID, "https://example.com/oldest", "2026-12-15 09:30:00")
	tieFirstID := insertTestLink(t, app, aliceID, "https://example.com/tie-first", "2026-12-16 12:00:00")
	tieSecondID := insertTestLink(t, app, aliceID, "https://example.com/tie-second", "2026-12-16 12:00:00")
	newestID := insertTestLink(t, app, aliceID, "https://example.com/newest", "2026-12-16 13:00:00")
	_ = insertTestLink(t, app, bobID, "https://example.com/bob-only", "2026-12-16 14:00:00")

	token, err := app.createSessionToken(t.Context(), aliceID, time.Now().UTC().Add(time.Hour))
	if err != nil {
		t.Fatalf("failed to create session token: %v", err)
	}

	req := httptest.NewRequest(http.MethodGet, "/api/v1/links", nil)
	//nolint:gosec // G124: test request cookie, not a Set-Cookie response
	req.AddCookie(&http.Cookie{Name: "session_token", Value: token})
	rec := httptest.NewRecorder()

	app.routes().ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status code = %d; want %d", rec.Code, http.StatusOK)
	}
	if got := rec.Header().Get("Content-Type"); got != "application/json" {
		t.Errorf("Content-Type = %q; want %q", got, "application/json")
	}

	var got struct {
		Links []map[string]any `json:"links"`
	}
	if err := json.NewDecoder(rec.Body).Decode(&got); err != nil {
		t.Fatalf("failed to decode response body: %v", err)
	}

	want := []map[string]any{
		{
			"id":         float64(newestID),
			"url":        "https://example.com/newest",
			"created_at": "2026-12-16T13:00:00Z",
		},
		{
			"id":         float64(tieSecondID),
			"url":        "https://example.com/tie-second",
			"created_at": "2026-12-16T12:00:00Z",
		},
		{
			"id":         float64(tieFirstID),
			"url":        "https://example.com/tie-first",
			"created_at": "2026-12-16T12:00:00Z",
		},
		{
			"id":         float64(oldestID),
			"url":        "https://example.com/oldest",
			"created_at": "2026-12-15T09:30:00Z",
		},
	}
	if diff := cmp.Diff(want, got.Links); diff != "" {
		t.Errorf("links mismatch (-want +got):\n%s", diff)
	}
}
