package catalog

import (
	"errors"
	"log/slog"
	"net/http"
	"strconv"
	"strings"

	"github.com/homoeo-ai/backend/internal/httpx"
)

const (
	defaultLimit = 20
	maxLimit     = 100
)

// Routes registers the catalog endpoints, backed by store.
func Routes(mux *http.ServeMux, store Store) {
	h := &handler{store: store}
	mux.HandleFunc("GET /api/medicines", h.list)
	mux.HandleFunc("GET /api/medicines/{id}", h.get)
}

type handler struct{ store Store }

func (h *handler) list(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	f := Filter{
		Query:   strings.TrimSpace(q.Get("q")),
		Brand:   q.Get("brand"),
		Potency: q.Get("potency"),
		Form:    q.Get("form"),
		InStock: q.Get("in_stock") == "true",
		Limit:   defaultLimit,
	}
	if v := q.Get("limit"); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil || n < 1 {
			httpx.Error(w, http.StatusBadRequest, "invalid limit")
			return
		}
		f.Limit = min(n, maxLimit)
	}
	if v := q.Get("offset"); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil || n < 0 {
			httpx.Error(w, http.StatusBadRequest, "invalid offset")
			return
		}
		f.Offset = n
	}

	page, err := h.store.List(r.Context(), f)
	if err != nil {
		slog.Error("catalog list failed", "err", err)
		httpx.Error(w, http.StatusInternalServerError, "could not load medicines")
		return
	}
	if page.Items == nil {
		page.Items = []Product{}
	}
	httpx.JSON(w, http.StatusOK, page)
}

func (h *handler) get(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id < 1 {
		httpx.Error(w, http.StatusBadRequest, "invalid id")
		return
	}
	p, err := h.store.Get(r.Context(), id)
	switch {
	case errors.Is(err, ErrNotFound):
		httpx.Error(w, http.StatusNotFound, "medicine not found")
	case err != nil:
		slog.Error("catalog get failed", "id", id, "err", err)
		httpx.Error(w, http.StatusInternalServerError, "could not load medicine")
	default:
		httpx.JSON(w, http.StatusOK, p)
	}
}
