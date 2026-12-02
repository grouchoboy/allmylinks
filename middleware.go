package main

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"errors"
	"net/http"
)

type contextKey string

const userIDContextKey = contextKey("user_id")

func (app *application) authenticate(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Add("Vary", "Cookie")

		cookie, err := r.Cookie("session_token")
		if err != nil {
			if errors.Is(err, http.ErrNoCookie) {
				next.ServeHTTP(w, r)
				return
			}
			app.serverErrorResponse(w, r, err)
			return
		}

		hash := sha256.Sum256([]byte(cookie.Value))
		userID, err := app.queries.GetSessionUserIDByTokenHash(r.Context(), hash[:])
		if err != nil {
			switch {
			case errors.Is(err, sql.ErrNoRows):
				http.SetCookie(w, &http.Cookie{
					Name:     "session_token",
					Value:    "",
					Path:     "/",
					MaxAge:   -1,
					HttpOnly: true,
					Secure:   app.config.env != "dev",
					SameSite: http.SameSiteLaxMode,
				})
				next.ServeHTTP(w, r)
			default:
				app.serverErrorResponse(w, r, err)
			}
			return
		}

		ctx := context.WithValue(r.Context(), userIDContextKey, userID)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}
