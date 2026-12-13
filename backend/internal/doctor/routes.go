package doctor

import (
	"net/http"

	"github.com/homoeo-ai/backend/internal/httpx"
)

// Routes registers the doctor endpoints.
func Routes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/doctor/reviews", httpx.NotImplemented)
	mux.HandleFunc("POST /api/doctor/reviews/{id}/approve", httpx.NotImplemented)
	mux.HandleFunc("POST /api/doctor/reviews/{id}/reject", httpx.NotImplemented)
}
