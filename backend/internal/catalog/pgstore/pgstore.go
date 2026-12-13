//go:build postgres

// Package pgstore is the PostgreSQL implementation of catalog.Store.
// Build with: go build -tags postgres ./...
package pgstore

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/homoeo-ai/backend/internal/catalog"
)

type Store struct{ pool *pgxpool.Pool }

func New(pool *pgxpool.Pool) *Store { return &Store{pool: pool} }

const selectCols = `
	p.id, p.remedy_id, r.name, COALESCE(r.common_name, ''), p.brand, p.potency, p.form,
	p.pack_size, p.price_paise, (p.stock > 0), p.requires_rx,
	COALESCE(r.description, ''), r.keywords`

func scan(row pgx.Row) (catalog.Product, error) {
	var p catalog.Product
	err := row.Scan(&p.ID, &p.RemedyID, &p.Name, &p.CommonName, &p.Brand, &p.Potency, &p.Form,
		&p.PackSize, &p.PricePaise, &p.InStock, &p.RequiresRx, &p.Description, &p.Keywords)
	return p, err
}

func (s *Store) List(ctx context.Context, f catalog.Filter) (catalog.Page, error) {
	// Named args keep the query parameterised; NULL / empty means "no filter".
	args := pgx.NamedArgs{
		"q":        f.Query,
		"brand":    f.Brand,
		"potency":  f.Potency,
		"form":     f.Form,
		"in_stock": f.InStock,
		"limit":    f.Limit,
		"offset":   f.Offset,
	}
	const where = `
	FROM products p JOIN remedies r ON r.id = p.remedy_id
	WHERE p.active
	  AND (@q = '' OR r.name ILIKE '%' || @q || '%'
	              OR r.common_name ILIKE '%' || @q || '%'
	              OR similarity(r.name, @q) > 0.3)
	  AND (@brand = ''   OR p.brand ILIKE @brand)
	  AND (@potency = '' OR p.potency ILIKE @potency)
	  AND (@form = ''    OR p.form ILIKE @form)
	  AND (NOT @in_stock OR p.stock > 0)`

	var page catalog.Page
	if err := s.pool.QueryRow(ctx, "SELECT count(*) "+where, args).Scan(&page.Total); err != nil {
		return page, fmt.Errorf("count products: %w", err)
	}

	rows, err := s.pool.Query(ctx,
		"SELECT "+selectCols+where+" ORDER BY r.name, p.potency, p.brand LIMIT @limit OFFSET @offset", args)
	if err != nil {
		return page, fmt.Errorf("list products: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		p, err := scan(rows)
		if err != nil {
			return page, fmt.Errorf("scan product: %w", err)
		}
		page.Items = append(page.Items, p)
	}
	return page, rows.Err()
}

func (s *Store) Get(ctx context.Context, id int64) (catalog.Product, error) {
	p, err := scan(s.pool.QueryRow(ctx,
		"SELECT "+selectCols+` FROM products p JOIN remedies r ON r.id = p.remedy_id
		 WHERE p.id = $1 AND p.active`, id))
	if errors.Is(err, pgx.ErrNoRows) {
		return p, catalog.ErrNotFound
	}
	return p, err
}
