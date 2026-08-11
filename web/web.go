package web

import (
	"html/template"
	"log/slog"
	"net/http"

	"github.com/go-playground/form/v4"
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

type TemplateData struct {
	Form any
}

type UserLoginForm struct {
	Email     string `form:"email"`
	Password  string `form:"password"`
	Validator `form:"-"`
}

func (app Application) Login(w http.ResponseWriter, r *http.Request) {
	tmpl, err := template.ParseFiles("./templates/base.html", "./templates/login.html")
	if err != nil {
		app.Logger.Error(err.Error())
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	data := TemplateData{
		Form: UserLoginForm{},
	}

	err = tmpl.ExecuteTemplate(w, "base", data)
	if err != nil {
		app.Logger.Error(err.Error())
		http.Error(w, "internal server error", http.StatusInternalServerError)
	}

}

func (app Application) LoginPost(w http.ResponseWriter, r *http.Request) {
	var loginForm UserLoginForm
	r.ParseForm()

	decoder := form.NewDecoder()
	err := decoder.Decode(&loginForm, r.PostForm)
	if err != nil {
		app.Logger.Error(err.Error())
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}

	app.Logger.Info("received", "loginForm", loginForm)

	http.Redirect(w, r, "/login", http.StatusSeeOther)
}
