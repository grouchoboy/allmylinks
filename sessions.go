package main

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/base64"
	"errors"
	"fmt"
	"net/http"
	"time"

	"golang.org/x/crypto/bcrypt"
	"grouchoboy.com/aml/internal/db"
	"grouchoboy.com/aml/internal/validator"
)

type CreateAuthenticationTokenResponse struct {
	AuthenticationToken string `json:"authentication_token"`
}

func (app *application) createAuthenticationTokenHandler(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}

	err := app.readJSON(r, &input)
	if err != nil {
		var badRequestErr *badRequestError
		switch {
		case errors.As(err, &badRequestErr):
			app.badRequestResponse(w, r, err)
		default:
			app.serverErrorResponse(w, r, err)
		}
		return
	}

	v := validator.New()
	v.Check(validator.NotBlank(input.Email), "email", "must be not blank")
	v.Check(validator.NotBlank(input.Password), "password", "must be not blank")

	if !v.Valid() {
		app.errorResponse(w, r, http.StatusUnprocessableEntity, v.Errors)
		return
	}

	user, err := app.queries.GetUserByEmail(r.Context(), input.Email)
	if err != nil {
		switch {
		case errors.Is(err, sql.ErrNoRows):
			app.invalidCredentialsResponse(w, r)
		default:
			app.serverErrorResponse(w, r, err)
		}
		return
	}

	err = bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(input.Password))
	if err != nil {
		switch {
		case errors.Is(err, bcrypt.ErrMismatchedHashAndPassword):
			app.invalidCredentialsResponse(w, r)
		default:
			app.serverErrorResponse(w, r, err)
		}
		return
	}

	expiresAt := time.Now().UTC().AddDate(1, 0, 0)
	token, err := app.createSessionToken(r.Context(), user.ID, expiresAt)
	if err != nil {
		app.serverErrorResponse(w, r, fmt.Errorf("error creating the session token: %w", err))
		return
	}

	//nolint:gosec // G124: Secure is false only in dev for local HTTP
	http.SetCookie(w, &http.Cookie{
		Name:     "session_token",
		Value:    token,
		Path:     "/",
		Expires:  expiresAt,
		HttpOnly: true,
		Secure:   app.config.env != "dev",
		SameSite: http.SameSiteLaxMode,
	})

	w.WriteHeader(http.StatusNoContent)
}

func (app *application) createSessionToken(ctx context.Context, userID int64, expiresAt time.Time) (string, error) {
	randomBytes := make([]byte, 32)
	_, err := rand.Read(randomBytes)
	if err != nil {
		return "", err
	}

	plaintext := base64.RawURLEncoding.EncodeToString(randomBytes)
	hash := sha256.Sum256([]byte(plaintext))

	err = app.queries.CreateSession(ctx, db.CreateSessionParams{
		TokenHash: hash[:],
		UserID:    userID,
		ExpiresAt: expiresAt.UTC().Format(time.DateTime),
	})
	if err != nil {
		return "", err
	}

	return plaintext, nil
}
