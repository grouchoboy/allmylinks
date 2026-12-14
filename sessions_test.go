package main

import (
	"encoding/json/v2"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"golang.org/x/crypto/bcrypt"
	"grouchoboy.com/aml/internal/db"
)

func TestCreateAuthenticationTokenHandler(t *testing.T) {
	t.Parallel()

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
	t.Parallel()

	app := newTestApp(t)
	body := strings.NewReader(`{"email":"missing@example.com","password":"secret"}`)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/sessions", body)
	rec := httptest.NewRecorder()

	app.routes().ServeHTTP(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Errorf("status code = %d; want %d", rec.Code, http.StatusUnauthorized)
	}
}

func TestCreateAuthenticationTokenHandlerErrors(t *testing.T) {
	t.Parallel()

	app := newTestApp(t)
	passwordHash, err := bcrypt.GenerateFromPassword([]byte("password"), bcrypt.DefaultCost)
	if err != nil {
		t.Fatalf("failed to create password hash: %v", err)
	}
	_, err = app.queries.CreateUser(t.Context(), db.CreateUserParams{
		Email:        "alice@example.com",
		PasswordHash: string(passwordHash),
	})
	if err != nil {
		t.Fatalf("failed to create test user: %v", err)
	}

	tests := []struct {
		name          string
		body          string
		wantStatus    int
		wantErrorKeys []string
	}{
		{
			name:       "malformed JSON",
			body:       `{`,
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "empty body",
			body:       ``,
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "wrong field type",
			body:       `{"email":123,"password":"password"}`,
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "trailing JSON data",
			body:       `{"email":"alice@example.com","password":"password"} {}`,
			wantStatus: http.StatusBadRequest,
		},
		{
			name:          "blank email",
			body:          `{"email":"   ","password":"password"}`,
			wantStatus:    http.StatusUnprocessableEntity,
			wantErrorKeys: []string{"email"},
		},
		{
			name:          "blank password",
			body:          `{"email":"alice@example.com","password":""}`,
			wantStatus:    http.StatusUnprocessableEntity,
			wantErrorKeys: []string{"password"},
		},
		{
			name:          "missing both fields",
			body:          `{}`,
			wantStatus:    http.StatusUnprocessableEntity,
			wantErrorKeys: []string{"email", "password"},
		},
		{
			name:       "wrong password",
			body:       `{"email":"alice@example.com","password":"wrong"}`,
			wantStatus: http.StatusUnauthorized,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPost, "/api/v1/sessions", strings.NewReader(tt.body))
			rec := httptest.NewRecorder()

			app.routes().ServeHTTP(rec, req)

			if rec.Code != tt.wantStatus {
				t.Errorf("status code = %d; want %d", rec.Code, tt.wantStatus)
			}

			for _, c := range rec.Result().Cookies() {
				if c.Name == "session_token" {
					t.Errorf("unexpected session_token cookie: %v", c)
				}
			}

			if tt.wantStatus == http.StatusUnprocessableEntity {
				var resp struct {
					Error map[string]string `json:"error"`
				}
				if err := json.UnmarshalRead(rec.Body, &resp); err != nil {
					t.Fatalf("failed to decode response body: %v", err)
				}
				for _, key := range tt.wantErrorKeys {
					if _, ok := resp.Error[key]; !ok {
						t.Errorf("expected error key %q in %v", key, resp.Error)
					}
				}
			}
		})
	}

	var count int
	err = app.db.QueryRowContext(t.Context(), "SELECT COUNT(*) FROM sessions").Scan(&count)
	if err != nil {
		t.Fatalf("failed to count sessions: %v", err)
	}
	if count != 0 {
		t.Errorf("session count = %d; want 0", count)
	}
}
