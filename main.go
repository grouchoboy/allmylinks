package main

import (
	"database/sql"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"time"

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
