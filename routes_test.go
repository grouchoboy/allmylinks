package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"testing/fstest"

	"github.com/google/go-cmp/cmp"
)

func TestUIHandlerRoutes(t *testing.T) {
	t.Parallel()

	uiFS := fstest.MapFS{
		".gitkeep":       {Data: []byte("")},
		"index.html":     {Data: []byte("<html>spa</html>")},
		"assets/app.js":  {Data: []byte("console.log('ok');")},
		"assets/.hidden": {Data: []byte("secret")},
		"favicon.svg":    {Data: []byte("<svg></svg>")},
	}

	app := newTestApp(t)
	app.uiFS = uiFS
	handler := app.routes()

	tests := []struct {
		name           string
		path           string
		wantStatus     int
		wantBody       string
		wantNoVaryCook bool
	}{
		{
			name:           "existing static asset",
			path:           "/assets/app.js",
			wantStatus:     http.StatusOK,
			wantBody:       "console.log('ok');",
			wantNoVaryCook: true,
		},
		{
			name:           "root serves index.html",
			path:           "/",
			wantStatus:     http.StatusOK,
			wantBody:       "<html>spa</html>",
			wantNoVaryCook: true,
		},
		{
			name:           "unknown non-API route falls back to index.html",
			path:           "/links",
			wantStatus:     http.StatusOK,
			wantBody:       "<html>spa</html>",
			wantNoVaryCook: true,
		},
		{
			name:           "existing directory falls back to index.html",
			path:           "/assets",
			wantStatus:     http.StatusOK,
			wantBody:       "<html>spa</html>",
			wantNoVaryCook: true,
		},
		{
			name:       "root dotfile returns 404",
			path:       "/.gitkeep",
			wantStatus: http.StatusNotFound,
		},
		{
			name:       "nested dotfile returns 404",
			path:       "/assets/.hidden",
			wantStatus: http.StatusNotFound,
		},
		{
			name:       "unmatched api route returns 404 instead of index.html",
			path:       "/api/v1/does-not-exist",
			wantStatus: http.StatusNotFound,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			req := httptest.NewRequest(http.MethodGet, tt.path, nil)
			rec := httptest.NewRecorder()

			handler.ServeHTTP(rec, req)

			if rec.Code != tt.wantStatus {
				t.Errorf("status code = %d; want %d", rec.Code, tt.wantStatus)
			}
			if tt.wantNoVaryCook {
				if vary := rec.Header().Values("Vary"); len(vary) > 0 {
					for _, v := range vary {
						if v == "Cookie" {
							t.Errorf("unexpected Vary: Cookie header on %s", tt.path)
						}
					}
				}
			}
			if tt.wantBody != "" {
				if diff := cmp.Diff(tt.wantBody, rec.Body.String()); diff != "" {
					t.Errorf("body mismatch (-want +got):\n%s", diff)
				}
			}
		})
	}
}

func TestUIHandlerMissingIndexHTML(t *testing.T) {
	t.Parallel()

	app := newTestApp(t)
	app.uiFS = fstest.MapFS{
		".gitkeep": {Data: []byte("")},
	}

	req := httptest.NewRequest(http.MethodGet, "/links", nil)
	rec := httptest.NewRecorder()

	app.routes().ServeHTTP(rec, req)

	if rec.Code != http.StatusNotFound {
		t.Errorf("status code = %d; want %d", rec.Code, http.StatusNotFound)
	}
}
