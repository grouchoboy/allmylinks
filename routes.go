package main

import (
	"embed"
	"io/fs"
	"net/http"
	"path"
	"slices"
	"strings"
)

//go:embed all:ui/dist
var uiDistFS embed.FS

type middlewareChain []func(http.Handler) http.Handler

func newChain(mws ...func(http.Handler) http.Handler) middlewareChain {
	return mws
}

func (c middlewareChain) append(mws ...func(http.Handler) http.Handler) middlewareChain {
	out := make(middlewareChain, 0, len(c)+len(mws))
	out = append(out, c...)
	return append(out, mws...)
}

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
	dynamic := newChain(app.authenticate)
	protected := dynamic.append(app.requireAuthenticatedUser)

	distFS := app.uiFS
	if distFS == nil {
		sub, err := fs.Sub(uiDistFS, "ui/dist")
		if err != nil {
			panic(err)
		}
		distFS = sub
	}

	mux := http.NewServeMux()
	mux.Handle("GET /api/v1/healthcheck", dynamic.thenFunc(app.healthcheckHandler))
	mux.Handle("POST /api/v1/sessions", dynamic.thenFunc(app.createAuthenticationTokenHandler))
	mux.Handle("GET /api/v1/me", protected.thenFunc(app.meHandler))
	mux.Handle("GET /api/v1/links", protected.thenFunc(app.listLinksHandler))
	mux.Handle("/api/", http.NotFoundHandler())
	mux.Handle("/", uiHandler(distFS))

	return newChain(app.recoverPanic).then(mux)
}

func uiHandler(fsys fs.FS) http.Handler {
	fileServer := http.FileServerFS(fsys)

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		cleanPath := strings.TrimPrefix(path.Clean(r.URL.Path), "/")
		if cleanPath != "" {
			for seg := range strings.SplitSeq(cleanPath, "/") {
				if strings.HasPrefix(seg, ".") {
					http.NotFound(w, r)
					return
				}
			}

			info, err := fs.Stat(fsys, cleanPath)
			if err == nil && !info.IsDir() {
				fileServer.ServeHTTP(w, r)
				return
			}
		}

		if _, err := fs.Stat(fsys, "index.html"); err != nil {
			http.NotFound(w, r)
			return
		}
		http.ServeFileFS(w, r, fsys, "index.html")
	})
}
