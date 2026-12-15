package auth

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func init() { iterations = 1000 } // keep tests fast

func newServer(t *testing.T) (*Service, *http.ServeMux, *MemStore) {
	t.Helper()
	store := NewMemStore()
	svc := New(store, false)
	mux := http.NewServeMux()
	svc.Routes(mux)
	mux.HandleFunc("GET /admin-only", svc.Require(RoleAdmin)(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	}))
	mux.HandleFunc("GET /any-user", svc.Require()(func(w http.ResponseWriter, r *http.Request) {
		u, _ := UserFrom(r.Context())
		_, _ = w.Write([]byte(u.Email))
	}))
	return svc, mux, store
}

func do(mux http.Handler, method, path, body string, cookie *http.Cookie) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	if cookie != nil {
		req.AddCookie(cookie)
	}
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	return rec
}

func sessionCookie(rec *httptest.ResponseRecorder) *http.Cookie {
	for _, c := range rec.Result().Cookies() {
		if c.Name == cookieName {
			return c
		}
	}
	return nil
}

const reg = `{"email":"Asha@Example.com ","password":"correct horse","name":"Asha"}`

func TestPasswordHash(t *testing.T) {
	h, err := HashPassword("secret-pass")
	if err != nil {
		t.Fatal(err)
	}
	if !VerifyPassword("secret-pass", h) || VerifyPassword("wrong", h) {
		t.Fatal("verify mismatch")
	}
	if VerifyPassword("x", "garbage") || VerifyPassword("x", "") {
		t.Fatal("malformed hash must not verify")
	}
	h2, _ := HashPassword("secret-pass")
	if h == h2 {
		t.Fatal("salt must differ per hash")
	}
}

func TestRegisterLoginMeLogout(t *testing.T) {
	_, mux, _ := newServer(t)

	rec := do(mux, "POST", "/api/auth/register", reg, nil)
	if rec.Code != 201 {
		t.Fatalf("register: %d %s", rec.Code, rec.Body)
	}
	c := sessionCookie(rec)
	if c == nil || !c.HttpOnly || c.SameSite != http.SameSiteLaxMode {
		t.Fatalf("bad session cookie: %+v", c)
	}
	if strings.Contains(rec.Body.String(), "password") {
		t.Fatal("response must not include password data")
	}
	if !strings.Contains(rec.Body.String(), `"role":"customer"`) || !strings.Contains(rec.Body.String(), "asha@example.com") {
		t.Fatalf("unexpected body: %s", rec.Body)
	}

	if rec := do(mux, "GET", "/api/auth/me", "", c); rec.Code != 200 {
		t.Fatalf("me: %d", rec.Code)
	}
	if rec := do(mux, "GET", "/any-user", "", c); rec.Body.String() != "asha@example.com" {
		t.Fatalf("Require did not set user: %q", rec.Body)
	}

	if rec := do(mux, "POST", "/api/auth/logout", "", c); rec.Code != 204 {
		t.Fatalf("logout: %d", rec.Code)
	}
	if rec := do(mux, "GET", "/api/auth/me", "", c); rec.Code != 401 {
		t.Fatalf("old cookie must be dead after logout, got %d", rec.Code)
	}

	rec = do(mux, "POST", "/api/auth/login", `{"email":"ASHA@example.com","password":"correct horse"}`, nil)
	if rec.Code != 200 || sessionCookie(rec) == nil {
		t.Fatalf("login: %d %s", rec.Code, rec.Body)
	}
}

func TestLoginFailuresLookIdentical(t *testing.T) {
	_, mux, _ := newServer(t)
	do(mux, "POST", "/api/auth/register", reg, nil)
	wrongPass := do(mux, "POST", "/api/auth/login", `{"email":"asha@example.com","password":"nope nope nope"}`, nil)
	noUser := do(mux, "POST", "/api/auth/login", `{"email":"ghost@example.com","password":"nope nope nope"}`, nil)
	if wrongPass.Code != 401 || noUser.Code != 401 || wrongPass.Body.String() != noUser.Body.String() {
		t.Fatalf("must not reveal which emails exist: %d %q vs %d %q", wrongPass.Code, wrongPass.Body, noUser.Code, noUser.Body)
	}
}

func TestRegisterValidation(t *testing.T) {
	_, mux, _ := newServer(t)
	cases := map[string]int{
		`{"email":"bad","password":"longenough","name":"A"}`:                   400,
		`{"email":"a@b.co","password":"short","name":"A"}`:                     400,
		`{"email":"a@b.co","password":"longenough","name":" "}`:                400,
		`{"email":"a@b.co","password":"longenough","name":"A","role":"admin"}`: 201, // role field ignored
	}
	for body, want := range cases {
		if rec := do(mux, "POST", "/api/auth/register", body, nil); rec.Code != want {
			t.Errorf("%s: got %d want %d", body, rec.Code, want)
		}
	}
	if rec := do(mux, "POST", "/api/auth/register", reg, nil); rec.Code != 201 {
		t.Fatal("setup register failed")
	}
	if rec := do(mux, "POST", "/api/auth/register", reg, nil); rec.Code != 409 {
		t.Errorf("duplicate email: got %d want 409", rec.Code)
	}
	req := httptest.NewRequest("POST", "/api/auth/register", strings.NewReader("email=a@b.co"))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != 415 {
		t.Errorf("form post: got %d want 415", rec.Code)
	}
}

func TestRegisterCannotGrantRole(t *testing.T) {
	_, mux, store := newServer(t)
	rec := do(mux, "POST", "/api/auth/register", `{"email":"a@b.co","password":"longenough","name":"A","role":"admin"}`, nil)
	c := sessionCookie(rec)
	if rec := do(mux, "GET", "/admin-only", "", c); rec.Code != 403 {
		t.Fatalf("customer must be forbidden from admin route, got %d", rec.Code)
	}
	// Promote in the store (as an operator would in the DB); the same session now passes.
	for k, v := range store.byEmail {
		v.User.Role = RoleAdmin
		store.byEmail[k] = v
		store.byID[v.User.ID] = v.User
	}
	if rec := do(mux, "GET", "/admin-only", "", c); rec.Code != 204 {
		t.Fatalf("admin must pass, got %d", rec.Code)
	}
	if rec := do(mux, "GET", "/admin-only", "", nil); rec.Code != 401 {
		t.Fatalf("anonymous must get 401, got %d", rec.Code)
	}
}
