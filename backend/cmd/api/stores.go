package main

import (
	"github.com/homoeo-ai/backend/internal/auth"
	"github.com/homoeo-ai/backend/internal/catalog"
)

// stores bundles the persistence backends chosen at build time (see store_*.go).
type stores struct {
	catalog catalog.Store
	auth    auth.Store
}
