// Package ondemand provides on-demand pricing query functionality for terraquote.
package ondemand

import (
	"context"

	"github.com/raafeh/terraquote/internal/pricing"
	"github.com/raafeh/terraquote/internal/pricing/cache"
)

// CacheBackendImpl implements CacheBackend using the pricing cache database.
// This provides the cache layer for the on-demand query engine, allowing.
// query results to be cached locally for fast subsequent lookups.
type CacheBackendImpl struct {
	// db is the database connection for storing and retrieving cached pricing data.
	db *cache.DB
}

// NewCacheBackend creates a new cache backend using the given database.
// The database should already be initialized and ready for use.
func NewCacheBackend(db *cache.DB) *CacheBackendImpl {
	return &CacheBackendImpl{
		db: db,
	}
}

// Get retrieves a cached price for the given request.
// This looks up pricing data in the local SQLite cache by provider, service, SKU, and region.
// Returns nil (with no error) if the price is not found in the cache.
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
// This allows on-demand query results to be cached for fast subsequent lookups.
// The cache uses upsert behavior, so existing entries are updated rather than duplicated.
func (c *CacheBackendImpl) Set(ctx context.Context, req QueryRequest, price pricing.Price) error {
	return c.db.InsertPricingEntry(price)
}

// Exists checks if a cached price exists for the given request.
// This is a lightweight check that doesn't retrieve the full price data,.
// useful for determining whether to query the API or use cached data.
func (c *CacheBackendImpl) Exists(ctx context.Context, req QueryRequest) (bool, error) {
	entry, err := c.db.GetPricingEntry(string(req.Provider), req.Service, req.SKU, req.Region)
	if err != nil {
		return false, err
	}
	return entry != nil, nil
}
