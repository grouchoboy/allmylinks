package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"golang.org/x/crypto/bcrypt"
	"grouchoboy.com/aml/internal/db"
)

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

	if rec.Code != http.StatusNoContent {
		t.Errorf("status code = %d; want %d", rec.Code, http.StatusNoContent)
	}

	var sessionCookie *http.Cookie
	for _, c := range rec.Result().Cookies() {
		if c.Name == "session_token" {
			sessionCookie = c
			break
		}
	}
	if sessionCookie == nil {
		t.Fatal("expected session_token cookie")
	}
	if sessionCookie.Value == "" {
		t.Error("expected non empty session_token cookie")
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
