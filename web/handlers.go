package web

import (
	"allmylinks/internal/storage"
	"allmylinks/internal/validator"
	"errors"
	"net/http"
)

func (app *Application) Home(w http.ResponseWriter, r *http.Request) {
	data := app.NewTemplateData(r)
	app.render(w, r, http.StatusOK, "home.html", data)
}

type UserLoginForm struct {
	Email               string `form:"email"`
	Password            string `form:"password"`
	validator.Validator `form:"-"`
}

func (app *Application) Login(w http.ResponseWriter, r *http.Request) {
	if app.isAuthenticated(r) {
		http.Redirect(w, r, "/", http.StatusSeeOther)
		return
	}
	data := app.NewTemplateData(r)
	data.Form = UserLoginForm{}
	app.render(w, r, http.StatusOK, "login.html", data)
}

func (app *Application) LoginPost(w http.ResponseWriter, r *http.Request) {
	var form UserLoginForm
	err := r.ParseForm()
	if err != nil {
		app.clientError(w, http.StatusBadRequest)
		return
	}

	form.Email = r.FormValue("email")
	form.Password = r.FormValue("password")

	form.CheckField(validator.NotBlank(form.Email), "email", "email must not be blank")
	form.CheckField(validator.NotBlank(form.Password), "password", "password must not be blank")

	if !form.Valid() {
		data := app.NewTemplateData(r)
		data.Form = form
		app.render(w, r, http.StatusUnprocessableEntity, "login.html", data)
		return
	}

	userID, err := app.Storage.Users.CheckPassword(form.Email, form.Password)
	if err != nil {
		if errors.Is(err, storage.ErrInvalidCredentials) {
			form.AddNonFieldError("Email or password is incorrect")
			data := app.NewTemplateData(r)
			data.Form = form
			app.render(w, r, http.StatusUnprocessableEntity, "login.html", data)
			return
		}
		app.serverError(w, r, err)
		return
	}

	if err := app.SessionManager.RenewToken(r.Context()); err != nil {
		app.serverError(w, r, err)
		return
	}

	app.SessionManager.Put(r.Context(), "authenticatedUserID", userID)
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func (app *Application) LogoutPost(w http.ResponseWriter, r *http.Request) {
	err := app.SessionManager.RenewToken(r.Context())
	if err != nil {
		app.serverError(w, r, err)
		return
	}

	app.SessionManager.Remove(r.Context(), "authenticatedUserID")
	http.Redirect(w, r, "/login", http.StatusSeeOther)
}
