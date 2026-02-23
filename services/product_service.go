package services

import (
	"fmt"

	"github.com/yuno/zafari-checkout/data"
)

// ProductService provides access to the in-memory product catalog.
// Products are indexed by ID at initialization for O(1) lookups.
type ProductService struct {
	products map[string]data.Product
}

func NewProductService() *ProductService {
	m := make(map[string]data.Product)
	for _, p := range data.Products {
		m[p.ID] = p
	}
	return &ProductService{products: m}
}

func (s *ProductService) List() []data.Product {
	return data.Products
}

func (s *ProductService) GetByID(id string) (*data.Product, error) {
	p, ok := s.products[id]
	if !ok {
		return nil, fmt.Errorf("product not found: %s", id)
	}
	return &p, nil
}
