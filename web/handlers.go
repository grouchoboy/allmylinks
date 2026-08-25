package web

import (
	"allmylinks/internal/validator"
	"net/http"
)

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
