package auth

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"log/slog"
	"mime"
	"net/http"
	"net/mail"
	"strings"
	"time"

	"github.com/homoeo-ai/backend/internal/httpx"
)

const (
	cookieName = "session"
	sessionTTL = 30 * 24 * time.Hour
	minPassLen = 8
	maxPassLen = 128
)

// Service holds auth dependencies and exposes the routes and middleware.
type Service struct {
	store        Store
	secureCookie bool
}

// New creates the service. Set secureCookie to true whenever the site is served over HTTPS.
func New(store Store, secureCookie bool) *Service {
	return &Service{store: store, secureCookie: secureCookie}
}

func (s *Service) Routes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/auth/register", s.register)
	mux.HandleFunc("POST /api/auth/login", s.login)
	mux.HandleFunc("POST /api/auth/logout", s.logout)
	mux.HandleFunc("GET /api/auth/me", s.me)
}

type ctxKey struct{}

// UserFrom returns the authenticated user placed in the context by Require.
func UserFrom(ctx context.Context) (User, bool) {
	u, ok := ctx.Value(ctxKey{}).(User)
	return u, ok
}

// Require wraps a handler so only signed-in users (optionally with one of roles) can reach it.
func (s *Service) Require(roles ...string) func(http.HandlerFunc) http.HandlerFunc {
	return func(next http.HandlerFunc) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			u, err := s.currentUser(r)
			if err != nil {
				httpx.Error(w, http.StatusUnauthorized, "sign in required")
				return
			}
			if len(roles) > 0 && !contains(roles, u.Role) {
				httpx.Error(w, http.StatusForbidden, "not allowed")
				return
			}
			next(w, r.WithContext(context.WithValue(r.Context(), ctxKey{}, u)))
		}
	}
}

func contains(list []string, v string) bool {
	for _, x := range list {
		if x == v {
			return true
		}
	}
	return false
}

func (s *Service) currentUser(r *http.Request) (User, error) {
	c, err := r.Cookie(cookieName)
	if err != nil || c.Value == "" {
		return User{}, ErrNotFound
	}
	return s.store.UserBySession(r.Context(), hashToken(c.Value))
}

func hashToken(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}

func newToken() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(b), nil
}

func (s *Service) startSession(w http.ResponseWriter, r *http.Request, userID int64) error {
	token, err := newToken()
	if err != nil {
		return err
	}
	expires := time.Now().Add(sessionTTL)
	if err := s.store.CreateSession(r.Context(), userID, hashToken(token), expires); err != nil {
		return err
	}
	http.SetCookie(w, &http.Cookie{
		Name: cookieName, Value: token, Path: "/", Expires: expires,
		HttpOnly: true, Secure: s.secureCookie, SameSite: http.SameSiteLaxMode,
	})
	return nil
}

// decode reads a small JSON body and requires the JSON content type, which blocks plain HTML form posts.
func decode(w http.ResponseWriter, r *http.Request, v any) bool {
	mt, _, _ := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if mt != "application/json" {
		httpx.Error(w, http.StatusUnsupportedMediaType, "expected application/json")
		return false
	}
	r.Body = http.MaxBytesReader(w, r.Body, 1<<16)
	if err := json.NewDecoder(r.Body).Decode(v); err != nil {
		httpx.Error(w, http.StatusBadRequest, "invalid request body")
		return false
	}
	return true
}

func normalizeEmail(e string) (string, bool) {
	e = strings.ToLower(strings.TrimSpace(e))
	addr, err := mail.ParseAddress(e)
	if err != nil || addr.Address != e || len(e) > 254 {
		return "", false
	}
	return e, true
}

func (s *Service) register(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Email, Password, Name, Phone string
	}
	if !decode(w, r, &in) {
		return
	}
	email, ok := normalizeEmail(in.Email)
	name := strings.TrimSpace(in.Name)
	switch {
	case !ok:
		httpx.Error(w, http.StatusBadRequest, "enter a valid email address")
		return
	case name == "" || len(name) > 100:
		httpx.Error(w, http.StatusBadRequest, "name is required")
		return
	case len(in.Password) < minPassLen || len(in.Password) > maxPassLen:
		httpx.Error(w, http.StatusBadRequest, "password must be 8 to 128 characters")
		return
	}

	hash, err := HashPassword(in.Password)
	if err != nil {
		slog.Error("hash password", "err", err)
		httpx.Error(w, http.StatusInternalServerError, "could not create account")
		return
	}
	u, err := s.store.CreateUser(r.Context(), User{Email: email, Name: name, Phone: strings.TrimSpace(in.Phone), Role: RoleCustomer}, hash)
	if errors.Is(err, ErrEmailTaken) {
		httpx.Error(w, http.StatusConflict, "an account with this email already exists")
		return
	}
	if err != nil {
		slog.Error("create user", "err", err)
		httpx.Error(w, http.StatusInternalServerError, "could not create account")
		return
	}
	if err := s.startSession(w, r, u.ID); err != nil {
		slog.Error("start session", "err", err)
		httpx.Error(w, http.StatusInternalServerError, "account created, but sign-in failed")
		return
	}
	httpx.JSON(w, http.StatusCreated, u)
}

// dummyHash is verified against when the email is unknown, so response time doesn't reveal which emails exist.
var dummyHash, _ = HashPassword("not-a-real-password")

func (s *Service) login(w http.ResponseWriter, r *http.Request) {
	var in struct{ Email, Password string }
	if !decode(w, r, &in) {
		return
	}
	email, _ := normalizeEmail(in.Email)
	c, err := s.store.CredentialsByEmail(r.Context(), email)
	hash := c.PasswordHash
	if err != nil {
		hash = dummyHash
	}
	passOK := VerifyPassword(in.Password, hash)
	if err != nil && !errors.Is(err, ErrNotFound) {
		slog.Error("login lookup", "err", err)
		httpx.Error(w, http.StatusInternalServerError, "could not sign in")
		return
	}
	if err != nil || !passOK {
		httpx.Error(w, http.StatusUnauthorized, "incorrect email or password")
		return
	}
	if err := s.startSession(w, r, c.User.ID); err != nil {
		slog.Error("start session", "err", err)
		httpx.Error(w, http.StatusInternalServerError, "could not sign in")
		return
	}
	httpx.JSON(w, http.StatusOK, c.User)
}

func (s *Service) logout(w http.ResponseWriter, r *http.Request) {
	if c, err := r.Cookie(cookieName); err == nil && c.Value != "" {
		if err := s.store.DeleteSession(r.Context(), hashToken(c.Value)); err != nil {
			slog.Error("delete session", "err", err)
		}
	}
	http.SetCookie(w, &http.Cookie{Name: cookieName, Value: "", Path: "/", MaxAge: -1,
		HttpOnly: true, Secure: s.secureCookie, SameSite: http.SameSiteLaxMode})
	w.WriteHeader(http.StatusNoContent)
}

func (s *Service) me(w http.ResponseWriter, r *http.Request) {
	u, err := s.currentUser(r)
	if err != nil {
		httpx.Error(w, http.StatusUnauthorized, "not signed in")
		return
	}
	httpx.JSON(w, http.StatusOK, u)
}
