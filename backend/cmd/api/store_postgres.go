//go:build postgres

package main

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/homoeo-ai/backend/internal/catalog"
	"github.com/homoeo-ai/backend/internal/catalog/pgstore"
	"github.com/homoeo-ai/backend/internal/config"
)

// Postgres build (-tags postgres): catalog backed by DATABASE_URL.
func newCatalogStore(cfg config.Config) (catalog.Store, func(), error) {
	pool, err := pgxpool.New(context.Background(), cfg.DatabaseURL)
	if err != nil {
		return nil, nil, err
	}
	return pgstore.New(pool), pool.Close, nil
}
