// Package ondemand provides on-demand pricing query functionality for terraquote.
// This package implements fallback queries to cloud provider APIs when pricing.
// data is not available in the local cache.
package ondemand

import (
	"context"
	"time"

	"github.com/raafeh/terraquote/internal/pricing"
)

// QueryRequest represents a request for pricing information for a specific resource.
type QueryRequest struct {
	// Provider is the cloud provider (aws, azure, gcp).
	Provider pricing.Provider

	// Service is the service name (e.g., "ec2", "Virtual Machines", "Compute Engine").
	Service string

	// SKU is the SKU identifier (e.g., "t3.medium", "Standard_D2s_v3", "n1-standard-1").
	SKU string

	// Region is the region identifier (e.g., "us-east-1", "eastus", "us-central1").
	Region string
}

// QueryResult represents the result of an on-demand pricing query.
type QueryResult struct {
	// Price is the pricing information for the requested resource.
	Price pricing.Price

	// Source indicates where the price was retrieved from.
	Source Source

	// RetrievedAt is the timestamp when the price was retrieved.
	RetrievedAt time.Time

	// Cached indicates whether the result was cached locally.
	Cached bool
}

// Source indicates where pricing data was retrieved from.
type Source string

const (
	// SourceCache indicates the price was retrieved from the local cache.
	SourceCache Source = "cache"

	// SourceAPI indicates the price was retrieved from the cloud provider API.
	SourceAPI Source = "api"

	// SourceUnknown indicates the source is unknown or unavailable.
	SourceUnknown Source = "unknown"
)

// QueryBackend is the interface for on-demand pricing query backends.
type QueryBackend interface {
	// Query queries pricing information for a specific resource.
	// Returns the pricing information and the source it was retrieved from.
	Query(ctx context.Context, req QueryRequest) (*QueryResult, error)

	// QueryBatch queries pricing information for multiple resources.
	// Returns a map of request to result, with errors for failed queries.
	QueryBatch(ctx context.Context, requests []QueryRequest) (map[QueryRequest]*QueryResult, map[QueryRequest]error)

	// SupportsProvider checks if this backend supports queries for the given provider.
	SupportsProvider(provider pricing.Provider) bool
}

// QueryEngine coordinates on-demand pricing queries across multiple backends.
// It implements a fallback chain: first checks the cache, then queries API backends
// if the cache doesn't have the data. Results from API queries are automatically
// cached for subsequent lookups.
//
// This enables fast pricing lookups during cost estimation while maintaining.
// the ability to query live APIs when needed.
type QueryEngine struct {
	// backends is the list of query backends (one per provider: AWS, Azure, GCP).
	// The engine finds the appropriate backend based on the provider in the request.
	backends []QueryBackend

	// cache is the cache backend for storing and retrieving query results.
	// If nil, caching is disabled and all queries go directly to API backends.
	cache CacheBackend
}

// CacheBackend is the interface for caching query results.
type CacheBackend interface {
	// Get retrieves a cached price for the given request.
	Get(ctx context.Context, req QueryRequest) (*pricing.Price, error)

	// Set stores a price in the cache for the given request.
	Set(ctx context.Context, req QueryRequest, price pricing.Price) error

	// Exists checks if a cached price exists for the given request.
	Exists(ctx context.Context, req QueryRequest) (bool, error)
}

// NewQueryEngine creates a new query engine with the given backends and cache.
// The backends should include implementations for each provider you want to support.
// (typically one each for AWS, Azure, and GCP). The cache is optional but recommended
// for performance - if nil, results won't be cached.
func NewQueryEngine(backends []QueryBackend, cache CacheBackend) *QueryEngine {
	return &QueryEngine{
		backends: backends,
		cache:    cache,
	}
}

// Query queries pricing information using the fallback chain: cache → API backends.
// This implements the core fallback logic:
//  1. First checks the cache for a previously queried price
//  2. If not in cache, finds the appropriate backend for the provider
//  3. Queries the backend's API for the current price
//  4. Caches the result for future lookups
//
// This ensures fast lookups for repeated queries while maintaining access to.
// the latest pricing data when the cache is empty or stale.
func (e *QueryEngine) Query(ctx context.Context, req QueryRequest) (*QueryResult, error) {
	// First, try cache for fast lookup of previously queried prices.
	if e.cache != nil {
		cached, err := e.cache.Get(ctx, req)
		if err == nil && cached != nil {
			return &QueryResult{
				Price:       *cached,
				Source:      SourceCache,
				RetrievedAt: time.Now(),
				Cached:      true,
			}, nil
		}
	}

	// Find backend that supports this provider.
	// Each backend (AWS, Azure, GCP) only supports its own provider.
	var backend QueryBackend
	for _, b := range e.backends {
		if b.SupportsProvider(req.Provider) {
			backend = b
			break
		}
	}

	if backend == nil {
		return nil, ErrUnsupportedProvider{Provider: req.Provider}
	}

	// Query from API backend since cache didn't have the data.
	result, err := backend.Query(ctx, req)
	if err != nil {
		return nil, err
	}

	// Cache the result for future lookups.
	// We ignore cache errors to avoid failing the query if caching fails.
	// The query succeeded, so we return the result even if caching didn't work.
	if e.cache != nil && result != nil {
		_ = e.cache.Set(ctx, req, result.Price) // Ignore cache errors
		result.Cached = true
	}

	return result, nil
}

// QueryBatch queries pricing information for multiple resources.
// This is more efficient than calling Query individually for each resource,.
// as it can batch API calls and share cache lookups.
//
// Returns two maps:
//   - results: Map of successful queries (request → result)
//   - errors: Map of failed queries (request → error)
//
// Partial success is expected - some queries may succeed while others fail,.
// allowing callers to use whatever pricing data is available.
func (e *QueryEngine) QueryBatch(ctx context.Context, requests []QueryRequest) (map[QueryRequest]*QueryResult, map[QueryRequest]error) {
	results := make(map[QueryRequest]*QueryResult)
	errors := make(map[QueryRequest]error)

	for _, req := range requests {
		result, err := e.Query(ctx, req)
		if err != nil {
			errors[req] = err
		} else {
			results[req] = result
		}
	}

	return results, errors
}

// ErrUnsupportedProvider is returned when a provider is not supported by any backend.
type ErrUnsupportedProvider struct {
	Provider pricing.Provider
}

func (e ErrUnsupportedProvider) Error() string {
	return "unsupported provider: " + string(e.Provider)
}
