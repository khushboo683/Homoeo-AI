package auth

import (
	"context"
	"strings"
	"sync"
	"time"
)

// MemStore is an in-memory Store for tests and database-free runs. Data is lost on restart.
type MemStore struct {
	mu       sync.Mutex
	nextID   int64
	byEmail  map[string]Credentials
	byID     map[int64]User
	sessions map[string]memSession
}

type memSession struct {
	userID  int64
	expires time.Time
}

func NewMemStore() *MemStore {
	return &MemStore{byEmail: map[string]Credentials{}, byID: map[int64]User{}, sessions: map[string]memSession{}}
}

func (m *MemStore) CreateUser(_ context.Context, u User, hash string) (User, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	key := strings.ToLower(u.Email)
	if _, ok := m.byEmail[key]; ok {
		return User{}, ErrEmailTaken
	}
	m.nextID++
	u.ID = m.nextID
	m.byEmail[key] = Credentials{User: u, PasswordHash: hash}
	m.byID[u.ID] = u
	return u, nil
}

func (m *MemStore) CredentialsByEmail(_ context.Context, email string) (Credentials, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	c, ok := m.byEmail[strings.ToLower(email)]
	if !ok {
		return Credentials{}, ErrNotFound
	}
	return c, nil
}

func (m *MemStore) CreateSession(_ context.Context, userID int64, tokenHash string, expires time.Time) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.sessions[tokenHash] = memSession{userID, expires}
	return nil
}

func (m *MemStore) UserBySession(_ context.Context, tokenHash string) (User, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	s, ok := m.sessions[tokenHash]
	if !ok || time.Now().After(s.expires) {
		return User{}, ErrNotFound
	}
	return m.byID[s.userID], nil
}

func (m *MemStore) DeleteSession(_ context.Context, tokenHash string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	delete(m.sessions, tokenHash)
	return nil
}
