package main

import "net/http"

func (app *application) routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/api/v1/healthcheck", app.healthcheckHandler)
	mux.HandleFunc("/api/v1/sessions", app.createAuthenticationTokenHandler)

	return mux
}
