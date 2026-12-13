package catalog

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

type fakeStore struct{ last Filter }

func (f *fakeStore) List(_ context.Context, flt Filter) (Page, error) {
	f.last = flt
	return Page{Total: 0}, nil
}

func (f *fakeStore) Get(_ context.Context, id int64) (Product, error) {
	if id == 1 {
		return Product{ID: 1, Name: "Arnica Montana"}, nil
	}
	return Product{}, ErrNotFound
}

func serve(t *testing.T, s Store, path string) *httptest.ResponseRecorder {
	t.Helper()
	mux := http.NewServeMux()
	Routes(mux, s)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
	return rec
}

func TestListParsesFilters(t *testing.T) {
	fs := &fakeStore{}
	rec := serve(t, fs, "/api/medicines?q=%20arnica%20&potency=30C&in_stock=true&limit=500&offset=10")
	if rec.Code != 200 {
		t.Fatalf("status %d", rec.Code)
	}
	want := Filter{Query: "arnica", Potency: "30C", InStock: true, Limit: maxLimit, Offset: 10}
	if fs.last != want {
		t.Fatalf("filter = %+v, want %+v", fs.last, want)
	}
	var page Page
	if err := json.Unmarshal(rec.Body.Bytes(), &page); err != nil || page.Items == nil {
		t.Fatalf("items must be [] not null: %s", rec.Body.String())
	}
}

func TestListRejectsBadParams(t *testing.T) {
	for _, p := range []string{"limit=0", "limit=x", "offset=-1"} {
		if rec := serve(t, &fakeStore{}, "/api/medicines?"+p); rec.Code != 400 {
			t.Errorf("%s: status %d, want 400", p, rec.Code)
		}
	}
}

func TestGet(t *testing.T) {
	cases := map[string]int{"/api/medicines/1": 200, "/api/medicines/2": 404, "/api/medicines/abc": 400}
	for path, want := range cases {
		if rec := serve(t, &fakeStore{}, path); rec.Code != want {
			t.Errorf("%s: status %d, want %d", path, rec.Code, want)
		}
	}
}
