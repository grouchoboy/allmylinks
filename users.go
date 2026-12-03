package main

import (
	"errors"
	"net/http"
)

func (app *application) meHandler(w http.ResponseWriter, r *http.Request) {
	userID, ok := app.contextGetUserID(r)
	if !ok {
		app.serverErrorResponse(w, r, errors.New("missing user_id in request context"))
		return
	}

	err := app.writeJSON(w, http.StatusOK, envelope{"user_id": userID}, nil)
	if err != nil {
		app.serverErrorResponse(w, r, err)
	}
}
