package web

import (
	"html/template"
	"log/slog"
	"net/http"
)

type Application struct {
	Logger *slog.Logger
}

func (app Application) Home(w http.ResponseWriter, r *http.Request) {
	tmpl, err := template.ParseFiles("./templates/base.html", "./templates/home.html")
	if err != nil {
		app.Logger.Error(err.Error())
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	err = tmpl.ExecuteTemplate(w, "base", nil)
	if err != nil {
		app.Logger.Error(err.Error())
		http.Error(w, "internal server error", http.StatusInternalServerError)
	}
}

func (app Application) Login(w http.ResponseWriter, r *http.Request) {
	tmpl, err := template.ParseFiles("./templates/base.html", "./templates/login.html")
	if err != nil {
		app.Logger.Error(err.Error())
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	err = tmpl.ExecuteTemplate(w, "base", nil)
	if err != nil {
		app.Logger.Error(err.Error())
		http.Error(w, "internal server error", http.StatusInternalServerError)
	}

}
