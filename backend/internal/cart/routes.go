package cart

import (
	"net/http"

	"github.com/homoeo-ai/backend/internal/httpx"
)

// Routes registers the cart endpoints.
func Routes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/cart", httpx.NotImplemented)
	mux.HandleFunc("POST /api/cart/items", httpx.NotImplemented)
	mux.HandleFunc("PATCH /api/cart/items/{id}", httpx.NotImplemented)
	mux.HandleFunc("DELETE /api/cart/items/{id}", httpx.NotImplemented)
}
