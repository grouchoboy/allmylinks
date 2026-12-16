package main

import (
	"errors"
	"net/http"
	"time"
)

type linkResponse struct {
	ID        int64  `json:"id"`
	URL       string `json:"url"`
	CreatedAt string `json:"created_at"`
}

func (app *application) listLinksHandler(w http.ResponseWriter, r *http.Request) {
	userID, ok := app.contextGetUserID(r)
	if !ok {
		app.serverErrorResponse(w, r, errors.New("missing user_id in request context"))
		return
	}

	links, err := app.queries.ListLinksByUserID(r.Context(), userID)
	if err != nil {
		app.serverErrorResponse(w, r, err)
		return
	}

	resp := make([]linkResponse, 0, len(links))
	for _, link := range links {
		createdAt, err := time.Parse(time.DateTime, link.CreatedAt)
		if err != nil {
			app.serverErrorResponse(w, r, err)
			return
		}
		resp = append(resp, linkResponse{
			ID:        link.ID,
			URL:       link.Url,
			CreatedAt: createdAt.UTC().Format(time.RFC3339),
		})
	}

	err = app.writeJSON(w, http.StatusOK, envelope{"links": resp}, nil)
	if err != nil {
		app.serverErrorResponse(w, r, err)
	}
}
