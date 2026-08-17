package web

import (
	"allmylinks/internal/validator"
	"bytes"
	"fmt"
	"html/template"
	"log/slog"
	"net/http"
)

type Application struct {
	Logger        *slog.Logger
	TemplateCache map[string]*template.Template
}

func (app Application) render(w http.ResponseWriter, r *http.Request, status int, page string, data TemplateData) {
	tmpl, ok := app.TemplateCache[page]
	if !ok {
		err := fmt.Errorf("the template %s does not exists", page)
		app.Logger.Error(err.Error())
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	buf := new(bytes.Buffer)
	err := tmpl.ExecuteTemplate(buf, "base", data)
	if err != nil {
		app.Logger.Error(err.Error())
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(status)
	buf.WriteTo(w)
}

func (app Application) Home(w http.ResponseWriter, r *http.Request) {
	app.render(w, r, http.StatusOK, "home.html", TemplateData{})
}

type UserLoginForm struct {
	Email               string `form:"email"`
	Password            string `form:"password"`
	validator.Validator `form:"-"`
}

func (app Application) Login(w http.ResponseWriter, r *http.Request) {
	data := NewTemplateData(r)
	data.Form = UserLoginForm{}
	app.render(w, r, http.StatusOK, "login.html", data)
}

func (app Application) LoginPost(w http.ResponseWriter, r *http.Request) {
	var loginForm UserLoginForm
	err := r.ParseForm()
	if err != nil {
		app.clientError(w, http.StatusBadRequest)
		return
	}

	// decoder := form.NewDecoder()
	// err = decoder.Decode(&loginForm, r.PostForm)
	// if err != nil {
	// 	app.clientError(w, http.StatusBadRequest)
	// 	return
	// }

	loginForm.Email = r.PostFormValue("email")
	loginForm.Password = r.PostFormValue("password")

	loginForm.CheckField(validator.NotBlank(loginForm.Email), "email", "email must not be blank")
	loginForm.CheckField(validator.NotBlank(loginForm.Password), "password", "password must not be blank")

	if !loginForm.Valid() {
		data := NewTemplateData(r)
		data.Form = loginForm
		app.render(w, r, http.StatusUnprocessableEntity, "login.html", data)
	}

	http.Redirect(w, r, "/home", http.StatusSeeOther)
}
