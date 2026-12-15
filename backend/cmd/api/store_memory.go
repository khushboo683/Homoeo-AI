//go:build !postgres

package main

import (
	"github.com/homoeo-ai/backend/internal/auth"
	"github.com/homoeo-ai/backend/internal/catalog"
	"github.com/homoeo-ai/backend/internal/config"
)

// Default build: in-memory data, no database needed. Accounts are lost on restart.
func newStores(_ config.Config) (stores, func(), error) {
	return stores{catalog: catalog.SampleStore(), auth: auth.NewMemStore()}, func() {}, nil
}
