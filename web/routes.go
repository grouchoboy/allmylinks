package web

import "net/http"

func (app Application) Routes() http.Handler {

	mux := http.NewServeMux()
	fileServer := http.FileServer(http.Dir("./static/"))
	mux.Handle("GET /static/", http.StripPrefix("/static", fileServer))

	mux.HandleFunc("/", app.Home)
	mux.HandleFunc("GET /login", app.Login)
	mux.HandleFunc("POST /login", app.LoginPost)

	return mux

}
