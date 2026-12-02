package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"grouchoboy.com/aml/internal/db"
)

func TestAuthenticateMiddleware(t *testing.T) {
	app := newTestApp(t)

	userID, err := app.queries.CreateUser(t.Context(), db.CreateUserParams{
		Email:        "alice@example.com",
		PasswordHash: "hashed-password",
	})
	if err != nil {
		t.Fatalf("failed to create test user: %v", err)
	}

	token, err := app.createSessionToken(userID, time.Now().UTC().Add(time.Hour))
	if err != nil {
		t.Fatalf("failed to create session token: %v", err)
	}

	var gotUserID int64
	var ok bool
	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotUserID, ok = r.Context().Value(userIDContextKey).(int64)
		w.WriteHeader(http.StatusOK)
	})

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.AddCookie(&http.Cookie{Name: "session_token", Value: token})
	rec := httptest.NewRecorder()

	app.authenticate(next).ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("status code = %d; want %d", rec.Code, http.StatusOK)
	}
	if got := rec.Header().Get("Vary"); got != "Cookie" {
		t.Errorf("Vary header = %q; want %q", got, "Cookie")
	}
	if !ok {
		t.Fatal("expected user_id in request context")
	}
	if gotUserID != userID {
		t.Errorf("context user_id = %d; want %d", gotUserID, userID)
	}
}

func TestAuthenticateMiddlewareNoCookie(t *testing.T) {
	app := newTestApp(t)

	var called bool
	var ctxVal any
	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		called = true
		ctxVal = r.Context().Value(userIDContextKey)
		w.WriteHeader(http.StatusOK)
	})

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rec := httptest.NewRecorder()

	app.authenticate(next).ServeHTTP(rec, req)

	if !called {
		t.Fatal("expected next handler to be called")
	}
	if got := rec.Header().Get("Vary"); got != "Cookie" {
		t.Errorf("Vary header = %q; want %q", got, "Cookie")
	}
	if ctxVal != nil {
		t.Errorf("expected nil context value, got %v", ctxVal)
	}
	if len(rec.Result().Cookies()) != 0 {
		t.Errorf("expected no Set-Cookie headers, got %v", rec.Result().Cookies())
	}
}

func TestAuthenticateMiddlewareInvalidAndExpiredToken(t *testing.T) {
	app := newTestApp(t)

	userID, err := app.queries.CreateUser(t.Context(), db.CreateUserParams{
		Email:        "bob@example.com",
		PasswordHash: "hashed-password",
	})
	if err != nil {
		t.Fatalf("failed to create test user: %v", err)
	}

	expiredToken, err := app.createSessionToken(userID, time.Now().UTC().Add(-time.Hour))
	if err != nil {
		t.Fatalf("failed to create expired session token: %v", err)
	}

	tests := []struct {
		name  string
		token string
	}{
		{name: "unknown token", token: "unknown-token"},
		{name: "expired token", token: expiredToken},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var called bool
			var ctxVal any
			next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				called = true
				ctxVal = r.Context().Value(userIDContextKey)
				w.WriteHeader(http.StatusOK)
			})

			req := httptest.NewRequest(http.MethodGet, "/", nil)
			req.AddCookie(&http.Cookie{Name: "session_token", Value: tt.token})
			rec := httptest.NewRecorder()

			app.authenticate(next).ServeHTTP(rec, req)

			if !called {
				t.Fatal("expected next handler to be called")
			}
			if got := rec.Header().Get("Vary"); got != "Cookie" {
				t.Errorf("Vary header = %q; want %q", got, "Cookie")
			}
			if ctxVal != nil {
				t.Errorf("expected nil context value, got %v", ctxVal)
			}

			var clearedCookie *http.Cookie
			for _, c := range rec.Result().Cookies() {
				if c.Name == "session_token" {
					clearedCookie = c
					break
				}
			}
			if clearedCookie == nil {
				t.Fatal("expected session_token cookie to be cleared")
			}
			if clearedCookie.Path != "/" {
				t.Errorf("cleared cookie Path = %q; want %q", clearedCookie.Path, "/")
			}
			if clearedCookie.MaxAge != -1 {
				t.Errorf("cleared cookie MaxAge = %d; want -1", clearedCookie.MaxAge)
			}
		})
	}
}
