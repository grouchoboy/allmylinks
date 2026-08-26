package main

import (
	"allmylinks/web"
	"database/sql"
	"log/slog"
	"net/http"
	"os"

	_ "modernc.org/sqlite"
)

func main() {
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))

	tmplCache, err := web.NewTemplateCache()
	if err != nil {
		logger.Error(err.Error())
		os.Exit(1)
	}

	db, err := sql.Open("sqlite", "file:app.db?_pragma=busy_timeout(5000)&_pragma=journal_mode(WAL)&_pragma=foreign_keys(ON)")
	if err != nil {
		logger.Error(err.Error())
		os.Exit(1)
	}

	err = db.Ping()
	if err != nil {
		db.Close()
		logger.Error(err.Error())
		os.Exit(1)
	}
	defer db.Close()

	app := web.Application{
		Logger:        logger,
		TemplateCache: tmplCache,
		DB:            db,
	}

	logger.Info("server running on port 8080")
	err = http.ListenAndServe(":8080", app.Routes())
	if err != nil {
		logger.Error(err.Error())
		os.Exit(1)
	}
}
