//go:build postgres

// Package pgstore is the PostgreSQL implementation of auth.Store.
package pgstore

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/homoeo-ai/backend/internal/auth"
)

type Store struct{ pool *pgxpool.Pool }

func New(pool *pgxpool.Pool) *Store { return &Store{pool: pool} }

const uniqueViolation = "23505"

func (s *Store) CreateUser(ctx context.Context, u auth.User, hash string) (auth.User, error) {
	err := s.pool.QueryRow(ctx,
		`INSERT INTO users (email, password_hash, name, phone, role)
		 VALUES ($1, $2, $3, NULLIF($4, ''), $5) RETURNING id`,
		u.Email, hash, u.Name, u.Phone, u.Role).Scan(&u.ID)
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == uniqueViolation {
		return auth.User{}, auth.ErrEmailTaken
	}
	return u, err
}

func (s *Store) CredentialsByEmail(ctx context.Context, email string) (auth.Credentials, error) {
	var c auth.Credentials
	err := s.pool.QueryRow(ctx,
		`SELECT id, email, name, COALESCE(phone, ''), role, password_hash
		 FROM users WHERE lower(email) = lower($1)`, email).
		Scan(&c.User.ID, &c.User.Email, &c.User.Name, &c.User.Phone, &c.User.Role, &c.PasswordHash)
	if errors.Is(err, pgx.ErrNoRows) {
		return c, auth.ErrNotFound
	}
	return c, err
}

func (s *Store) CreateSession(ctx context.Context, userID int64, tokenHash string, expires time.Time) error {
	_, err := s.pool.Exec(ctx,
		`INSERT INTO sessions (token_hash, user_id, expires_at) VALUES ($1, $2, $3)`,
		tokenHash, userID, expires)
	return err
}

func (s *Store) UserBySession(ctx context.Context, tokenHash string) (auth.User, error) {
	var u auth.User
	err := s.pool.QueryRow(ctx,
		`SELECT u.id, u.email, u.name, COALESCE(u.phone, ''), u.role
		 FROM sessions s JOIN users u ON u.id = s.user_id
		 WHERE s.token_hash = $1 AND s.expires_at > now()`, tokenHash).
		Scan(&u.ID, &u.Email, &u.Name, &u.Phone, &u.Role)
	if errors.Is(err, pgx.ErrNoRows) {
		return u, auth.ErrNotFound
	}
	return u, err
}

func (s *Store) DeleteSession(ctx context.Context, tokenHash string) error {
	_, err := s.pool.Exec(ctx, `DELETE FROM sessions WHERE token_hash = $1`, tokenHash)
	return err
}
