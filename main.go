package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"grouchoboy.com/aml/internal/db"
	_ "modernc.org/sqlite"
)

type config struct {
	port   int
	env    string
	dbPath string
}

type application struct {
	config  config
	logger  *slog.Logger
	db      *sql.DB
	queries *db.Queries
	uiFS    fs.FS
}

func main() {
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))

	dbPath := os.Getenv("DB_PATH")
	if dbPath == "" {
		dbPath = "./app.db"
	}

	cfg := config{
		port:   3000,
		env:    "dev",
		dbPath: dbPath,
	}

	dsn := fmt.Sprintf("file:%s?_pragma=journal_mode(WAL)&_pragma=synchronous(NORMAL)&_pragma=foreign_keys(ON)&_pragma=busy_timeout(5000)", cfg.dbPath)
	conn, err := sql.Open("sqlite", dsn)
	if err != nil {
		logger.Error("error opening database", "error", err)
		os.Exit(1)
	}
	defer func() {
		_ = conn.Close()
	}()

	if err := conn.Ping(); err != nil {
		logger.Error("error connecting to database", "error", err)
		os.Exit(1)
	}

	queries := db.New(conn)

	app := &application{
		config:  cfg,
		logger:  logger,
		db:      conn,
		queries: queries,
	}

	if err := serve(app); err != nil {
		logger.Error(err.Error())
		os.Exit(1)
	}
}

func serve(app *application) error {
	srv := &http.Server{
		Addr:         fmt.Sprintf(":%d", app.config.port),
		Handler:      app.routes(),
		IdleTimeout:  time.Minute,
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 10 * time.Second,
		ErrorLog:     slog.NewLogLogger(app.logger.Handler(), slog.LevelError),
	}

	shutdownError := make(chan error)

	go func() {
		quit := make(chan os.Signal, 1)
		signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
		s := <-quit

		app.logger.Info("stopping server", "addr", srv.Addr, "signal", s.String())

		shutdownError <- srv.Shutdown(context.Background())
	}()

	app.logger.Info("starting server", "addr", srv.Addr, "env", app.config.env)
	err := srv.ListenAndServe()
	if !errors.Is(err, http.ErrServerClosed) {
		return err
	}

	err = <-shutdownError
	if err != nil {
		return err
	}

	app.logger.Info("shutdown complete")
	return nil
}
