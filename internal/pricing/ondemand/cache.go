// Package ondemand provides on-demand pricing query functionality for terraquote.
package ondemand

import (
	"context"

	"github.com/raafeh/terraquote/internal/pricing"
	"github.com/raafeh/terraquote/internal/pricing/cache"
)

// CacheBackendImpl implements CacheBackend using the pricing cache database.
type CacheBackendImpl struct {
	db *cache.DB
}

// NewCacheBackend creates a new cache backend using the given database.
func NewCacheBackend(db *cache.DB) *CacheBackendImpl {
	return &CacheBackendImpl{
		db: db,
	}
}

// Get retrieves a cached price for the given request.
func (c *CacheBackendImpl) Get(ctx context.Context, req QueryRequest) (*pricing.Price, error) {
	entry, err := c.db.GetPricingEntry(string(req.Provider), req.Service, req.SKU, req.Region)
	if err != nil {
		return nil, err
	}
	if entry == nil {
		return nil, nil
	}

	return &pricing.Price{
		Provider: entry.Provider,
		Service:  entry.Service,
		SKU:      entry.SKU,
		Region:   entry.Region,
		Amount:   entry.Price,
		Unit:     entry.Unit,
	}, nil
}

// Set stores a price in the cache for the given request.
func (c *CacheBackendImpl) Set(ctx context.Context, req QueryRequest, price pricing.Price) error {
	return c.db.InsertPricingEntry(price)
}

// Exists checks if a cached price exists for the given request.
func (c *CacheBackendImpl) Exists(ctx context.Context, req QueryRequest) (bool, error) {
	entry, err := c.db.GetPricingEntry(string(req.Provider), req.Service, req.SKU, req.Region)
	if err != nil {
		return false, err
	}
	return entry != nil, nil
}
