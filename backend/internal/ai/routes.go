package ai

import (
	"net/http"

	"github.com/homoeo-ai/backend/internal/httpx"
)

// Routes registers the ai endpoints.
func Routes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/ai/suggestions", httpx.NotImplemented)
	mux.HandleFunc("GET /api/ai/suggestions/{id}", httpx.NotImplemented)
	mux.HandleFunc("POST /api/ai/suggestions/{id}/send-to-doctor", httpx.NotImplemented)
}
