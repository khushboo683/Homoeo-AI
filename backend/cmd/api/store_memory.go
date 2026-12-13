//go:build !postgres

package main

import (
	"github.com/homoeo-ai/backend/internal/catalog"
	"github.com/homoeo-ai/backend/internal/config"
)

// Default build: in-memory sample data, no database needed.
func newCatalogStore(_ config.Config) (catalog.Store, func(), error) {
	return catalog.SampleStore(), func() {}, nil
}
