package main

import "net/http"

func (app *application) listLinksHandler(w http.ResponseWriter, r *http.Request) {
	err := app.writeJSON(w, http.StatusOK, envelope{"links": []any{}}, nil)
	if err != nil {
		app.serverErrorResponse(w, r, err)
	}
}
