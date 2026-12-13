package catalog

import (
	"context"
	"strings"
)

// MemStore is an in-memory Store, used for tests and for running the API
// without a database.
type MemStore struct{ products []Product }

func NewMemStore(products []Product) *MemStore { return &MemStore{products: products} }

// SampleStore returns a MemStore with a handful of products.
func SampleStore() *MemStore {
	arnica := Product{RemedyID: 1, Name: "Arnica Montana", CommonName: "Leopard's bane",
		Description: "Bruises, injuries, muscle soreness, shock", Keywords: []string{"bruise", "injury", "sprain"}}
	nux := Product{RemedyID: 2, Name: "Nux Vomica", CommonName: "Poison nut",
		Description: "Indigestion, constipation, irritability", Keywords: []string{"indigestion", "constipation"}}
	mk := func(base Product, id int64, brand, potency, form, pack string, price int, stock bool) Product {
		base.ID, base.Brand, base.Potency, base.Form, base.PackSize, base.PricePaise, base.InStock =
			id, brand, potency, form, pack, price, stock
		return base
	}
	return NewMemStore([]Product{
		mk(arnica, 1, "SBL", "30C", "dilution", "30 ml", 9500, true),
		mk(arnica, 2, "SBL", "200C", "dilution", "30 ml", 12000, true),
		mk(arnica, 3, "Dr. Reckeweg", "30C", "globules", "10 g", 8500, false),
		mk(nux, 4, "SBL", "30C", "dilution", "30 ml", 9500, true),
		mk(nux, 5, "Dr. Reckeweg", "200C", "dilution", "30 ml", 13000, true),
	})
}

func (m *MemStore) List(_ context.Context, f Filter) (Page, error) {
	var matched []Product
	for _, p := range m.products {
		if f.Query != "" && !strings.Contains(strings.ToLower(p.Name+" "+p.CommonName), strings.ToLower(f.Query)) {
			continue
		}
		if f.Brand != "" && !strings.EqualFold(p.Brand, f.Brand) ||
			f.Potency != "" && !strings.EqualFold(p.Potency, f.Potency) ||
			f.Form != "" && !strings.EqualFold(p.Form, f.Form) ||
			f.InStock && !p.InStock {
			continue
		}
		matched = append(matched, p)
	}
	total := len(matched)
	lo := min(f.Offset, total)
	hi := total
	if f.Limit > 0 {
		hi = min(lo+f.Limit, total)
	}
	return Page{Items: matched[lo:hi], Total: total}, nil
}

func (m *MemStore) Get(_ context.Context, id int64) (Product, error) {
	for _, p := range m.products {
		if p.ID == id {
			return p, nil
		}
	}
	return Product{}, ErrNotFound
}
