// Package lookup provides a unified interface for looking up pricing information.
// It integrates the pricing cache and on-demand query engine to provide.
// fast lookups with automatic fallback to API queries when needed.
package lookup

import (
	"context"
	"fmt"

	"github.com/raafeh/terraquote/internal/pricing"
	"github.com/raafeh/terraquote/internal/pricing/cache"
	"github.com/raafeh/terraquote/internal/pricing/custom"
	"github.com/raafeh/terraquote/internal/pricing/ondemand"
)

// CachedEngine provides a unified interface for looking up pricing information.
// It integrates the pricing cache and on-demand query engine to provide.
// fast lookups with automatic fallback to API queries when needed.
type CachedEngine struct {
	// db is the pricing cache database for fast lookups.
	db *cache.DB

	// queryEngine is the on-demand query engine for API fallback.
	// If nil, only cache lookups will be performed.
	queryEngine *ondemand.QueryEngine

	// offline indicates whether the engine is in offline mode.
	// When true, API queries are skipped and only cache lookups are performed.
	offline bool

	// customMatcher is an optional custom pricing matcher.
	// If set, custom pricing will be checked before standard pricing.
	customMatcher *custom.Matcher
}

// Config holds configuration for the lookup engine.
type Config struct {
	// DB is the pricing cache database.
	// Required for cache lookups.
	DB *cache.DB

	// QueryEngine is the on-demand query engine.
	// Optional - if nil, only cache lookups will be performed.
	QueryEngine *ondemand.QueryEngine

	// CustomPricingFile is an optional custom pricing file.
	// If provided, custom pricing will be checked before standard pricing.
	CustomPricingFile *custom.PricingFile
}

// NewEngine creates a new pricing lookup engine.
// The engine uses the cache for fast lookups and optionally falls back.
// to on-demand API queries when cache data is unavailable.
func NewEngine(config Config) (*CachedEngine, error) {
	if config.DB == nil {
		return nil, fmt.Errorf("database is required")
	}

	engine := &CachedEngine{
		db:          config.DB,
		queryEngine: config.QueryEngine,
		offline:     false, // Default to online mode
	}

	// Initialize custom pricing matcher if custom pricing file is provided.
	if config.CustomPricingFile != nil {
		engine.customMatcher = custom.NewMatcher(config.CustomPricingFile)
	}

	return engine, nil
}

// SetOffline sets the offline mode for the engine.
// When offline is true, API queries are skipped and only cache lookups are performed.
func (e *CachedEngine) SetOffline(offline bool) {
	e.offline = offline
}

// IsOffline returns whether the engine is in offline mode.
func (e *CachedEngine) IsOffline() bool {
	return e.offline
}

// Engine is the interface for pricing lookup engines.
// Both CachedEngine and LiveEngine implement this interface.
// The interface name Engine is appropriate here as it's the primary abstraction.
//
//revive:disable:exported
type Engine interface {
	// Lookup retrieves pricing information for a resource.
	Lookup(ctx context.Context, req Request) (*Result, error)

	// LookupBatch retrieves pricing information for multiple resources.
	LookupBatch(ctx context.Context, requests []Request) (map[Request]*Result, error)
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

	// SourceBundled indicates the price is from bundled/embedded pricing data.
	// This is used for free resources or resources with known fixed costs.
	SourceBundled Source = "bundled"

	// SourceUnknown indicates the source is unknown or unavailable.
	SourceUnknown Source = "unknown"
)

// Lookup retrieves pricing information for a resource.
// It first checks custom pricing (if configured), then the cache, then falls back to on-demand API queries if available.
// Returns a Result with Found=false if pricing cannot be found.
//
// API queries are skipped if the engine is in offline mode.
func (e *CachedEngine) Lookup(ctx context.Context, req Request) (*Result, error) {
	// First, get list price from cache or API.
	var listPrice float64
	var listUnit string
	var listSource Source

	// Try cache lookup.
	entry, err := e.db.GetPricingEntry(string(req.Provider), req.Service, req.SKU, req.Region)
	if err != nil {
		return nil, fmt.Errorf("failed to query cache: %w", err)
	}

	if entry != nil {
		listPrice = entry.Price
		listUnit = entry.Unit
		listSource = SourceCache
	} else {
		// Cache miss - try on-demand query if available and not offline.
		if e.queryEngine != nil && !e.offline {
			queryReq := ondemand.QueryRequest{
				Provider: req.Provider,
				Service:  req.Service,
				SKU:      req.SKU,
				Region:   req.Region,
			}

			result, err := e.queryEngine.Query(ctx, queryReq)
			if err == nil && result != nil {
				listPrice = result.Price.Amount
				listUnit = result.Price.Unit
				if result.Source == ondemand.SourceAPI {
					listSource = SourceAPI
				} else {
					listSource = SourceCache
				}
			}
		}
	}

	// If we have a list price, check custom pricing.
	if e.customMatcher != nil && listPrice > 0 {
		matchReq := custom.MatchRequest{
			Provider: req.Provider,
			Service:  req.Service,
			SKU:      req.SKU,
			Region:   req.Region,
		}

		matchResult := e.customMatcher.Match(matchReq, listPrice)
		if matchResult.Found {
			// Custom pricing found - use it.
			customUnit := matchResult.Unit
			if customUnit == "" {
				customUnit = listUnit
			}

			return &Result{
				Price: pricing.Price{
					Provider: string(req.Provider),
					Service:  req.Service,
					SKU:      req.SKU,
					Region:   req.Region,
					Amount:   matchResult.Price,
					Unit:     customUnit,
				},
				Source: SourceCache, // Custom pricing uses cache source
				Found:  true,
			}, nil
		}
	}

	// No custom pricing match - return list price if we have it.
	if listPrice > 0 {
		return &Result{
			Price: pricing.Price{
				Provider: string(req.Provider),
				Service:  req.Service,
				SKU:      req.SKU,
				Region:   req.Region,
				Amount:   listPrice,
				Unit:     listUnit,
			},
			Source: listSource,
			Found:  true,
		}, nil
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
//
// API queries are skipped if the engine is in offline mode.
func (e *CachedEngine) LookupBatch(ctx context.Context, requests []Request) (map[Request]*Result, error) {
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
			// Check custom pricing if configured.
			if e.customMatcher != nil {
				matchReq := custom.MatchRequest{
					Provider: req.Provider,
					Service:  req.Service,
					SKU:      req.SKU,
					Region:   req.Region,
				}
				matchResult := e.customMatcher.Match(matchReq, entry.Price)
				if matchResult.Found {
					customUnit := matchResult.Unit
					if customUnit == "" {
						customUnit = entry.Unit
					}
					results[req] = &Result{
						Price: pricing.Price{
							Provider: string(req.Provider),
							Service:  entry.Service,
							SKU:      entry.SKU,
							Region:   entry.Region,
							Amount:   matchResult.Price,
							Unit:     customUnit,
						},
						Source: SourceCache,
						Found:  true,
					}
					continue
				}
			}

			// No custom pricing match - use list price.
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

	// For cache misses, try on-demand queries if available and not offline.
	if e.queryEngine != nil && !e.offline && len(cacheMisses) > 0 {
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
			_ = queryErrors // Errors are intentionally ignored to continue with successful queries
		}
		_ = queryResults // Results are used in subsequent processing

		// Map query results back to lookup requests.
		for i, req := range cacheMisses {
			queryReq := queryRequests[i]
			if result, ok := queryResults[queryReq]; ok && result != nil {
				// Check custom pricing if configured.
				if e.customMatcher != nil {
					matchReq := custom.MatchRequest{
						Provider: req.Provider,
						Service:  req.Service,
						SKU:      req.SKU,
						Region:   req.Region,
					}
					matchResult := e.customMatcher.Match(matchReq, result.Price.Amount)
					if matchResult.Found {
						customUnit := matchResult.Unit
						if customUnit == "" {
							customUnit = result.Price.Unit
						}
						results[req] = &Result{
							Price: pricing.Price{
								Provider: string(req.Provider),
								Service:  req.Service,
								SKU:      req.SKU,
								Region:   req.Region,
								Amount:   matchResult.Price,
								Unit:     customUnit,
							},
							Source: SourceCache,
							Found:  true,
						}
						continue
					}
				}

				// No custom pricing match - use list price.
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
