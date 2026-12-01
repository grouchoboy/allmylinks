package main

import "net/http"

func (app *application) routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/v1/healthcheck", app.healthcheckHandler)
	mux.HandleFunc("POST /api/v1/sessions", app.createAuthenticationTokenHandler)

	return mux
}
