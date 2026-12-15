package auth

import (
	"context"
	"errors"
	"time"
)

var (
	ErrEmailTaken = errors.New("auth: email already registered")
	ErrNotFound   = errors.New("auth: not found")
)

// Roles. Registration only ever creates RoleCustomer; the others are granted in the database.
const (
	RoleCustomer   = "customer"
	RoleDoctor     = "doctor"
	RolePharmacist = "pharmacist"
	RoleAdmin      = "admin"
)

// User is the public view of an account (never includes the password hash).
type User struct {
	ID    int64  `json:"id"`
	Email string `json:"email"`
	Name  string `json:"name"`
	Phone string `json:"phone,omitempty"`
	Role  string `json:"role"`
}

// Credentials is a user plus the stored password hash, used only for login.
type Credentials struct {
	User         User
	PasswordHash string
}

// Store is the persistence contract for accounts and sessions.
// Sessions are keyed by the SHA-256 hash of the cookie token, never the token itself.
type Store interface {
	CreateUser(ctx context.Context, u User, passwordHash string) (User, error) // ErrEmailTaken
	CredentialsByEmail(ctx context.Context, email string) (Credentials, error) // ErrNotFound
	CreateSession(ctx context.Context, userID int64, tokenHash string, expires time.Time) error
	UserBySession(ctx context.Context, tokenHash string) (User, error) // ErrNotFound if missing or expired
	DeleteSession(ctx context.Context, tokenHash string) error
}
