package web

import (
	"net/http"
	"slices"
)

func (app *Application) Routes() http.Handler {
	dynamic := chainMiddleware(
		app.recoverPanic,
		app.SessionManager.LoadAndSave,
		commonHeaders,
		app.logRequest,
		preventCSRF,
		app.authenticate,
	)

	protected := chainMiddleware(
		dynamic,
		app.requireAuthentication,
	)

	mux := http.NewServeMux()

	fileServer := http.FileServer(http.Dir("./static/"))
	mux.Handle("GET /static/", http.StripPrefix("/static", fileServer))

	mux.Handle("GET /login", dynamic.then(app.Login))
	mux.Handle("POST /login", dynamic.then(app.LoginPost))

	mux.Handle("GET /{$}", protected.then(app.Home))
	mux.Handle("POST /logout", protected.then(app.LogoutPost))

	return mux
}

type middleware func(http.Handler) http.Handler

func chainMiddleware(middlewares ...middleware) middleware {
	return func(final http.Handler) http.Handler {
		for _, m := range slices.Backward(middlewares) {
			final = m(final)
		}
		return final
	}
}

func (m middleware) then(fn http.HandlerFunc) http.Handler {
	return m(fn)
}
