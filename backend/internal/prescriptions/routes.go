package prescriptions

import (
	"net/http"

	"github.com/homoeo-ai/backend/internal/httpx"
)

// Routes registers the prescriptions endpoints.
func Routes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/prescriptions", httpx.NotImplemented)
	mux.HandleFunc("GET /api/prescriptions/{id}", httpx.NotImplemented)
	mux.HandleFunc("POST /api/prescriptions/{id}/confirm", httpx.NotImplemented)
}
