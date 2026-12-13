package orders

import (
	"net/http"

	"github.com/homoeo-ai/backend/internal/httpx"
)

// Routes registers the orders endpoints.
func Routes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/orders", httpx.NotImplemented)
	mux.HandleFunc("GET /api/orders", httpx.NotImplemented)
	mux.HandleFunc("GET /api/orders/{id}", httpx.NotImplemented)
}
