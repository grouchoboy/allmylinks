package main

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/base64"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"time"

	"golang.org/x/crypto/bcrypt"
	"grouchoboy.com/aml/internal/db"
	_ "modernc.org/sqlite"
)

type config struct {
	port int
	env  string
}

type application struct {
	config  config
	logger  *slog.Logger
	db      *sql.DB
	queries *db.Queries
}

func main() {
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))

	conn, err := sql.Open("sqlite", "file:./app.db?_pragma=journal_mode(WAL)&_pragma=synchronous(NORMAL)&_pragma=foreign_keys(ON)")
	if err != nil {
		logger.Error("error opening database", "error", err)
	}
	defer conn.Close()

	queries := db.New(conn)

	app := &application{
		config: config{
			port: 3000,
			env:  "dev",
		},
		logger:  logger,
		db:      conn,
		queries: queries,
	}

	srv := &http.Server{
		Addr:         fmt.Sprintf(":%d", app.config.port),
		Handler:      app.routes(),
		IdleTimeout:  time.Minute,
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 10 * time.Second,
		ErrorLog:     slog.NewLogLogger(logger.Handler(), slog.LevelError),
	}

	logger.Info("starting server", "addr", srv.Addr, "env", app.config.env)
	err = srv.ListenAndServe()
	logger.Error(err.Error())
	os.Exit(1)
}

func (app *application) routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/api/v1/healthcheck", app.healthcheckHandler)
	mux.HandleFunc("/api/v1/sessions", app.createAuthenticationTokenHandler)

	return mux
}

func (app *application) healthcheckHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.Write([]byte(`{"status":"available"}`))
}

type CreateAuthenticationTokenResponse struct {
	AuthenticationToken string `json:"authentication_token"`
}

func (app *application) createAuthenticationTokenHandler(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}

	err := app.readJSON(w, r, &input)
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

	// here should go the validation

	// get the user by email
	user, err := app.queries.GetUserByEmail(context.Background(), input.Email)
	if err != nil {
		switch {
		case errors.Is(err, sql.ErrNoRows):
			app.invalidCredentialsResponse(w, r)
		default:
			app.serverErrorResponse(w, r, err)
		}
		return
	}

	// check if password matches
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

	// generate a token

	token, err := app.createSessionToken(user.ID, time.Now().AddDate(1, 0, 0))
	if err != nil {
		app.serverErrorResponse(w, r, fmt.Errorf("error creating the session token: %w", err))
		return
	}

	// return the token
	res := CreateAuthenticationTokenResponse{
		AuthenticationToken: token,
	}
	err = app.writeJSON(w, http.StatusCreated, envelope{"response": res}, nil)
	if err != nil {
		app.serverErrorResponse(w, r, err)
	}
}

func (app *application) createSessionToken(userID int64, expiresAt time.Time) (string, error) {
	randomBytes := make([]byte, 32)
	_, err := rand.Read(randomBytes)
	if err != nil {
		return "", err
	}

	plaintext := base64.RawURLEncoding.EncodeToString(randomBytes)
	hash := sha256.Sum256([]byte(plaintext))

	err = app.queries.CreateSession(context.Background(), db.CreateSessionParams{
		TokenHash: hash[:],
		UserID:    userID,
		ExpiresAt: expiresAt.UTC().Format(time.DateTime),
	})
	if err != nil {
		return "", err
	}

	return plaintext, nil
}

type badRequestError struct {
	Message string
}

func (e badRequestError) Error() string {
	return e.Message
}

func (app *application) logError(r *http.Request, err error) {
	var (
		method = r.Method
		uri    = r.URL.RequestURI()
	)

	app.logger.Error(err.Error(), "method", method, "uri", uri)
}

func (app *application) errorResponse(w http.ResponseWriter, r *http.Request, status int, message any) {
	env := envelope{"error": message}

	err := app.writeJSON(w, status, env, nil)
	if err != nil {
		app.logError(r, err)
		w.WriteHeader(http.StatusInternalServerError)
	}
}

func (app *application) badRequestResponse(w http.ResponseWriter, r *http.Request, err error) {
	app.errorResponse(w, r, http.StatusBadRequest, err.Error())
}

func (app *application) serverErrorResponse(w http.ResponseWriter, r *http.Request, err error) {
	app.logError(r, err)
	message := "the server encounter a problem and could not process your request"
	app.errorResponse(w, r, http.StatusInternalServerError, message)
}

func (app *application) invalidCredentialsResponse(w http.ResponseWriter, r *http.Request) {
	message := "invalid authentication credentials"
	app.errorResponse(w, r, http.StatusUnauthorized, message)
}
