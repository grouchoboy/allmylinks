package web

import (
	"html/template"
	"net/http"
	"path/filepath"

	"github.com/justinas/nosurf"
)

type TemplateData struct {
	Form            any
	Token           string
	IsAuthenticated bool
}

func (app *Application) NewTemplateData(r *http.Request) TemplateData {
	return TemplateData{
		Token:           nosurf.Token(r),
		IsAuthenticated: app.isAuthenticated(r),
	}
}

func NewTemplateCache() (map[string]*template.Template, error) {
	cache := map[string]*template.Template{}

	// pages, err := fs.Glob(ui.Files, "html/pages/*html")
	pages, err := filepath.Glob("templates/pages/*.html")
	if err != nil {
		return nil, err
	}

	for _, page := range pages {
		name := filepath.Base(page)

		// patterns := []string{
		// 	"html/base.html",
		// 	"html/partials/*.html",
		// 	page,
		// }

		// ts, err := template.New(name).Funcs(functions).ParseFS(ui.Files, patterns...)

		// if err != nil {
		// 	return nil, err
		// }

		// ts, err := template.New(name).Funcs(functions).ParseFiles("../templates/base.html")
		ts, err := template.New(name).ParseFiles("templates/base.html")

		if err != nil {
			return nil, err
		}

		// ts, err = ts.ParseGlob("./ui/html/partials/*.html")
		// if err != nil {
		// return nil, err
		// }

		ts, err = ts.ParseFiles(page)
		if err != nil {
			return nil, err
		}

		cache[name] = ts
	}

	return cache, nil
}
