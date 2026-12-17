package main

import (
	"crypto/sha256"
	"database/sql"
	"errors"
	"fmt"
	"net/http"
)

func (app *application) recoverPanic(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if pv := recover(); pv != nil {
				if err, ok := pv.(error); ok && errors.Is(err, http.ErrAbortHandler) {
					panic(pv)
				}
				w.Header().Set("Connection", "close")
				app.serverErrorResponse(w, r, fmt.Errorf("%v", pv))
			}
		}()

		next.ServeHTTP(w, r)
	})
}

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
				//nolint:gosec // G124: Secure is false only in dev for local HTTP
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

		r = app.contextSetUserID(r, userID)
		next.ServeHTTP(w, r)
	})
}

func (app *application) requireAuthenticatedUser(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Add("Cache-Control", "no-store")

		_, ok := app.contextGetUserID(r)
		if !ok {
			app.errorResponse(w, r, http.StatusUnauthorized, "you must be authenticated to access this resource")
			return
		}

		next.ServeHTTP(w, r)
	})
}
