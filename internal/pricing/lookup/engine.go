// Package lookup provides a unified interface for looking up pricing information.
// It integrates the pricing cache and on-demand query engine to provide.
// fast lookups with automatic fallback to API queries when needed.
package lookup

import (
	"context"
	"fmt"

	"github.com/raafeh/terraquote/internal/pricing"
	"github.com/raafeh/terraquote/internal/pricing/cache"
	"github.com/raafeh/terraquote/internal/pricing/ondemand"
)

// Engine provides a unified interface for looking up pricing information.
// It integrates the pricing cache and on-demand query engine to provide.
// fast lookups with automatic fallback to API queries when needed.
type Engine struct {
	// db is the pricing cache database for fast lookups.
	db *cache.DB

	// queryEngine is the on-demand query engine for API fallback.
	// If nil, only cache lookups will be performed.
	queryEngine *ondemand.QueryEngine
}

// Config holds configuration for the lookup engine.
type Config struct {
	// DB is the pricing cache database.
	// Required for cache lookups.
	DB *cache.DB

	// QueryEngine is the on-demand query engine.
	// Optional - if nil, only cache lookups will be performed.
	QueryEngine *ondemand.QueryEngine
}

// NewEngine creates a new pricing lookup engine.
// The engine uses the cache for fast lookups and optionally falls back.
// to on-demand API queries when cache data is unavailable.
func NewEngine(config Config) (*Engine, error) {
	if config.DB == nil {
		return nil, fmt.Errorf("database is required")
	}

	return &Engine{
		db:          config.DB,
		queryEngine: config.QueryEngine,
	}, nil
}

// Request represents a request for pricing information.
type Request struct {
	// Provider is the cloud provider (aws, azure, gcp).
	Provider pricing.Provider

	// Service is the service name (e.g., "ec2", "Virtual Machines", "Compute Engine").
	Service string

	// SKU is the SKU identifier (e.g., "t3.medium", "Standard_D2s_v3", "n1-standard-1").
	SKU string

	// Region is the region identifier (e.g., "us-east-1", "eastus", "us-central1").
	Region string
}

// Result represents the result of a pricing lookup.
type Result struct {
	// Price is the pricing information for the requested resource.
	Price pricing.Price

	// Source indicates where the price was retrieved from.
	Source Source

	// Found indicates whether pricing information was found.
	Found bool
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

// Lookup retrieves pricing information for a resource.
// It first checks the cache, then falls back to on-demand API queries if available.
// Returns a Result with Found=false if pricing cannot be found.
func (e *Engine) Lookup(ctx context.Context, req Request) (*Result, error) {
	// First, try cache lookup.
	entry, err := e.db.GetPricingEntry(string(req.Provider), req.Service, req.SKU, req.Region)
	if err != nil {
		return nil, fmt.Errorf("failed to query cache: %w", err)
	}

	if entry != nil {
		return &Result{
			Price: pricing.Price{
				Provider: entry.Provider,
				Service:  entry.Service,
				SKU:      entry.SKU,
				Region:   entry.Region,
				Amount:   entry.Price,
				Unit:     entry.Unit,
			},
			Source: SourceCache,
			Found:  true,
		}, nil
	}

	// Cache miss - try on-demand query if available.
	if e.queryEngine != nil {
		queryReq := ondemand.QueryRequest{
			Provider: req.Provider,
			Service:  req.Service,
			SKU:      req.SKU,
			Region:   req.Region,
		}

		result, err := e.queryEngine.Query(ctx, queryReq)
		if err != nil {
			// Query failed, but don't return error - just indicate not found.
			return &Result{
				Found:  false,
				Source: SourceUnknown,
			}, nil
		}

		if result != nil {
			// Convert on-demand result to lookup result.
			source := SourceCache
			if result.Source == ondemand.SourceAPI {
				source = SourceAPI
			}

			return &Result{
				Price:  result.Price,
				Source: source,
				Found:  true,
			}, nil
		}
	}

	// Not found in cache or API.
	return &Result{
		Found:  false,
		Source: SourceUnknown,
	}, nil
}

// LookupBatch retrieves pricing information for multiple resources.
// This is more efficient than calling Lookup individually, as it can.
// batch cache queries and share on-demand query operations.
func (e *Engine) LookupBatch(ctx context.Context, requests []Request) (map[Request]*Result, error) {
	results := make(map[Request]*Result)

	// First, try cache lookups for all requests.
	var cacheMisses []Request
	for _, req := range requests {
		entry, err := e.db.GetPricingEntry(string(req.Provider), req.Service, req.SKU, req.Region)
		if err != nil {
			// Cache error - mark as cache miss and try API.
			cacheMisses = append(cacheMisses, req)
			continue
		}

		if entry != nil {
			results[req] = &Result{
				Price: pricing.Price{
					Provider: entry.Provider,
					Service:  entry.Service,
					SKU:      entry.SKU,
					Region:   entry.Region,
					Amount:   entry.Price,
					Unit:     entry.Unit,
				},
				Source: SourceCache,
				Found:  true,
			}
		} else {
			cacheMisses = append(cacheMisses, req)
		}
	}

	// For cache misses, try on-demand queries if available.
	if e.queryEngine != nil && len(cacheMisses) > 0 {
		queryRequests := make([]ondemand.QueryRequest, 0, len(cacheMisses))
		for _, req := range cacheMisses {
			queryRequests = append(queryRequests, ondemand.QueryRequest{
				Provider: req.Provider,
				Service:  req.Service,
				SKU:      req.SKU,
				Region:   req.Region,
			})
		}

		queryResults, queryErrors := e.queryEngine.QueryBatch(ctx, queryRequests)
		if queryErrors != nil {
			// Some queries may have failed, but continue with successful ones.
		}

		// Map query results back to lookup requests.
		for i, req := range cacheMisses {
			queryReq := queryRequests[i]
			if result, ok := queryResults[queryReq]; ok && result != nil {
				source := SourceCache
				if result.Source == ondemand.SourceAPI {
					source = SourceAPI
				}

				results[req] = &Result{
					Price:  result.Price,
					Source: source,
					Found:  true,
				}
			} else {
				// Not found.
				results[req] = &Result{
					Found:  false,
					Source: SourceUnknown,
				}
			}
		}
	} else {
		// No query engine - mark cache misses as not found.
		for _, req := range cacheMisses {
			results[req] = &Result{
				Found:  false,
				Source: SourceUnknown,
			}
		}
	}

	return results, nil
}
