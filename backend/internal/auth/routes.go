package auth

import (
	"net/http"

	"github.com/homoeo-ai/backend/internal/httpx"
)

// Routes registers the auth endpoints.
func Routes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/auth/register", httpx.NotImplemented)
	mux.HandleFunc("POST /api/auth/login", httpx.NotImplemented)
	mux.HandleFunc("POST /api/auth/logout", httpx.NotImplemented)
	mux.HandleFunc("GET /api/auth/me", httpx.NotImplemented)
}
