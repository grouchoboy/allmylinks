package web

import "net/http"

func (app Application) Routes() http.Handler {

	dynamic := func(fn func(http.ResponseWriter, *http.Request)) http.Handler {
		return app.recoverPanic(
			app.SessionManager.LoadAndSave(
				commonHeaders(
					app.logRequest(
						preventCSRF(
							http.HandlerFunc(fn))))))
	}

	mux := http.NewServeMux()

	fileServer := http.FileServer(http.Dir("./static/"))
	mux.Handle("GET /static/", http.StripPrefix("/static", fileServer))

	mux.Handle("/", dynamic(app.Home))
	mux.Handle("GET /login", dynamic(app.Login))
	mux.Handle("POST /login", dynamic(app.LoginPost))
	mux.Handle("POST /logout", dynamic(app.LogoutPost))

	return mux
}
