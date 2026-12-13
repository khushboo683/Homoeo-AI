package catalog

import (
	"net/http"

	"github.com/homoeo-ai/backend/internal/httpx"
)

// Routes registers the catalog endpoints.
func Routes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/medicines", httpx.NotImplemented)
	mux.HandleFunc("GET /api/medicines/{id}", httpx.NotImplemented)
}
