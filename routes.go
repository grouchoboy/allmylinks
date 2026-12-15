package main

import (
	"net/http"
	"slices"
)

type middlewareChain []func(http.Handler) http.Handler

func newChain(mws ...func(http.Handler) http.Handler) middlewareChain {
	return mws
}

// func (c middlewareChain) append(mws ...func(http.Handler) http.Handler) middlewareChain {
// 	out := make(middlewareChain, 0, len(c)+len(mws))
// 	out = append(out, c...)
// 	return append(out, mws...)
// }

func (c middlewareChain) then(h http.Handler) http.Handler {
	for _, m := range slices.Backward(c) {
		h = m(h)
	}
	return h
}

func (c middlewareChain) thenFunc(fn http.HandlerFunc) http.Handler {
	return c.then(fn)
}

func (app *application) routes() http.Handler {
	standard := newChain(app.authenticate)
	protected := newChain(app.requireAuthenticatedUser)

	mux := http.NewServeMux()
	mux.Handle("GET /api/v1/healthcheck", http.HandlerFunc(app.healthcheckHandler))
	mux.Handle("POST /api/v1/sessions", http.HandlerFunc(app.createAuthenticationTokenHandler))
	mux.Handle("GET /api/v1/me", protected.thenFunc(app.meHandler))
	mux.Handle("GET /api/v1/links", protected.thenFunc(app.listLinksHandler))

	return standard.then(mux)
}
