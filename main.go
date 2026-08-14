package main

import (
	"allmylinks/web"
	"log/slog"
	"net/http"
	"os"
)

func main() {
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))

	tmplCache, err := web.NewTemplateCache()
	if err != nil {
		logger.Error(err.Error())
		os.Exit(1)
	}

	app := web.Application{
		Logger:        logger,
		TemplateCache: tmplCache}

	logger.Info("server running on port 8080")
	err = http.ListenAndServe(":8080", app.Routes())
	if err != nil {
		logger.Error(err.Error())
		os.Exit(1)
	}
}
