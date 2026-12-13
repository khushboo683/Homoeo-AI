package catalog

import (
	"context"
	"errors"
)

// ErrNotFound is returned by a Store when a product does not exist.
var ErrNotFound = errors.New("catalog: not found")

// Product is one sellable item: a remedy in a specific potency, form and pack.
type Product struct {
	ID         int64  `json:"id"`
	RemedyID   int64  `json:"remedy_id"`
	Name       string `json:"name"`
	CommonName string `json:"common_name,omitempty"`
	Brand      string `json:"brand"`
	Potency    string `json:"potency"`
	Form       string `json:"form"`
	PackSize   string `json:"pack_size"`
	PricePaise int    `json:"price_paise"`
	InStock    bool   `json:"in_stock"`
	RequiresRx bool   `json:"requires_rx"`
	// Detail-only fields.
	Description string   `json:"description,omitempty"`
	Keywords    []string `json:"keywords,omitempty"`
}

// Filter describes a catalog query. Zero values mean "no filter".
type Filter struct {
	Query   string
	Brand   string
	Potency string
	Form    string
	InStock bool
	Limit   int
	Offset  int
}

// Page is a page of products plus the total number of matches.
type Page struct {
	Items []Product `json:"items"`
	Total int       `json:"total"`
}

// Store is the persistence contract for the catalog.
type Store interface {
	List(ctx context.Context, f Filter) (Page, error)
	Get(ctx context.Context, id int64) (Product, error)
}
