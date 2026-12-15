//go:build postgres

package main

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"

	authpg "github.com/homoeo-ai/backend/internal/auth/pgstore"
	catalogpg "github.com/homoeo-ai/backend/internal/catalog/pgstore"
	"github.com/homoeo-ai/backend/internal/config"
)

// Postgres build (-tags postgres): everything backed by DATABASE_URL.
func newStores(cfg config.Config) (stores, func(), error) {
	pool, err := pgxpool.New(context.Background(), cfg.DatabaseURL)
	if err != nil {
		return stores{}, nil, err
	}
	return stores{catalog: catalogpg.New(pool), auth: authpg.New(pool)}, pool.Close, nil
}
