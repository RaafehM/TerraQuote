// Package lookup provides a live API-only pricing lookup engine.
// This engine queries cloud provider APIs directly without using a cache.
package lookup

import (
	"context"
	"fmt"
	"time"

	"github.com/raafeh/terraquote/internal/logging"
	"github.com/raafeh/terraquote/internal/pricing"
	"github.com/raafeh/terraquote/internal/pricing/custom"
	"github.com/raafeh/terraquote/internal/pricing/ondemand"
)

// LiveEngine provides a live API-only interface for looking up pricing information.
// It queries cloud provider APIs directly without using a cache, ensuring real-time pricing data.
type LiveEngine struct {
	// queryEngine is the on-demand query engine for API queries.
	// Required - all pricing lookups go through this engine.
	queryEngine *ondemand.QueryEngine

	// customMatcher is an optional custom pricing matcher.
	// If set, custom pricing will be checked before standard pricing.
	customMatcher *custom.Matcher

	// logger is the logger for verbose output.
	// If nil, no verbose logging is performed.
	logger logging.Logger

	// verbose indicates whether verbose logging should be enabled.
	verbose bool
}

// LiveConfig holds configuration for the live lookup engine.
type LiveConfig struct {
	// QueryEngine is the on-demand query engine.
	// Required - all pricing lookups go through this engine.
	QueryEngine *ondemand.QueryEngine

	// CustomPricingFile is an optional custom pricing file.
	// If provided, custom pricing will be checked before standard pricing.
	CustomPricingFile *custom.PricingFile

	// Logger is an optional logger for verbose output.
	// If provided and Verbose is true, detailed logging will be performed.
	Logger logging.Logger

	// Verbose indicates whether verbose logging should be enabled.
	Verbose bool
}

// NewLiveEngine creates a new live pricing lookup engine.
// The engine queries cloud provider APIs directly without using a cache.
func NewLiveEngine(config LiveConfig) (*LiveEngine, error) {
	if config.QueryEngine == nil {
		return nil, fmt.Errorf("query engine is required")
	}

	engine := &LiveEngine{
		queryEngine: config.QueryEngine,
		logger:      config.Logger,
		verbose:     config.Verbose,
	}

	// Initialize custom pricing matcher if custom pricing file is provided.
	if config.CustomPricingFile != nil {
		engine.customMatcher = custom.NewMatcher(config.CustomPricingFile)
	}

	return engine, nil
}

// Lookup retrieves pricing information for a resource by querying the API directly.
// API errors are non-fatal and return Found=false with error details.
//
// Verbose logging (if enabled) shows:
// 1. Resource being processed
// 2. API call initiation
// 3. API response parsing
// 4. Price returned
func (e *LiveEngine) Lookup(ctx context.Context, req Request) (*Result, error) {
	// Log resource being processed if verbose.
	if e.verbose && e.logger != nil {
		e.logger.Info("processing_resource",
			"provider", req.Provider,
			"service", req.Service,
			"sku", req.SKU,
			"region", req.Region,
		)
	}

	// Build query request.
	queryReq := ondemand.QueryRequest{
		Provider: req.Provider,
		Service:  req.Service,
		SKU:      req.SKU,
		Region:   req.Region,
	}

	// Log API call initiation if verbose.
	if e.verbose && e.logger != nil {
		e.logger.Info("making_api_call",
			"provider", req.Provider,
			"service", req.Service,
			"sku", req.SKU,
			"region", req.Region,
		)
	}

	startTime := time.Now()

	// Query API directly (no cache).
	result, err := e.queryEngine.Query(ctx, queryReq)
	duration := time.Since(startTime)

	// Handle API errors gracefully (non-fatal).
	if err != nil {
		if e.verbose && e.logger != nil {
			e.logger.Warn("api_call_failed",
				"provider", req.Provider,
				"service", req.Service,
				"sku", req.SKU,
				"region", req.Region,
				"error", err.Error(),
				"duration_ms", duration.Milliseconds(),
			)
		}

		// Return not found with error details, but don't fail the estimation.
		return &Result{
			Found:  false,
			Source: SourceUnknown,
		}, nil
	}

	// Log API response parsing if verbose.
	if e.verbose && e.logger != nil {
		e.logger.Info("parsing_api_response",
			"provider", req.Provider,
			"service", req.Service,
			"sku", req.SKU,
			"region", req.Region,
			"duration_ms", duration.Milliseconds(),
		)
	}

	// Check if we got a result.
	if result == nil {
		if e.verbose && e.logger != nil {
			e.logger.Warn("api_call_no_result",
				"provider", req.Provider,
				"service", req.Service,
				"sku", req.SKU,
				"region", req.Region,
			)
		}

		return &Result{
			Found:  false,
			Source: SourceUnknown,
		}, nil
	}

	// Extract price from result.
	listPrice := result.Price.Amount
	listUnit := result.Price.Unit
	listSource := SourceAPI // Live engine always uses API

	// Check custom pricing if configured.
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

			// Log price returned if verbose.
			if e.verbose && e.logger != nil {
				e.logger.Info("price_returned",
					"provider", req.Provider,
					"service", req.Service,
					"sku", req.SKU,
					"region", req.Region,
					"price", matchResult.Price,
					"unit", customUnit,
					"source", "custom",
					"duration_ms", duration.Milliseconds(),
				)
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

	// Log price returned if verbose.
	if e.verbose && e.logger != nil {
		// Format price for display.
		priceStr := formatPriceForDisplay(listPrice, listUnit)
		e.logger.Info("price_returned",
			"provider", req.Provider,
			"service", req.Service,
			"sku", req.SKU,
			"region", req.Region,
			"price", listPrice,
			"unit", listUnit,
			"price_display", priceStr,
			"source", "api",
			"duration_ms", duration.Milliseconds(),
		)
	}

	// Return list price.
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

// LookupBatch retrieves pricing information for multiple resources.
// This is more efficient than calling Lookup individually, as it can batch API calls.
//
// API errors are non-fatal - failed queries return Found=false but don't stop processing.
func (e *LiveEngine) LookupBatch(ctx context.Context, requests []Request) (map[Request]*Result, error) {
	results := make(map[Request]*Result)

	// Convert to query requests.
	queryRequests := make([]ondemand.QueryRequest, 0, len(requests))
	for _, req := range requests {
		// Log resource being processed if verbose.
		if e.verbose && e.logger != nil {
			e.logger.Info("processing_resource",
				"provider", req.Provider,
				"service", req.Service,
				"sku", req.SKU,
				"region", req.Region,
			)
		}

		queryRequests = append(queryRequests, ondemand.QueryRequest{
			Provider: req.Provider,
			Service:  req.Service,
			SKU:      req.SKU,
			Region:   req.Region,
		})
	}

	// Log batch API call initiation if verbose.
	if e.verbose && e.logger != nil {
		e.logger.Info("making_batch_api_call",
			"count", len(queryRequests),
		)
	}

	startTime := time.Now()

	// Query batch from API.
	queryResults, queryErrors := e.queryEngine.QueryBatch(ctx, queryRequests)
	duration := time.Since(startTime)

	// Log batch API response parsing if verbose.
	if e.verbose && e.logger != nil {
		e.logger.Info("parsing_batch_api_response",
			"count", len(queryRequests),
			"successful", len(queryResults),
			"errors", len(queryErrors),
			"duration_ms", duration.Milliseconds(),
		)
	}

	// Map query results back to lookup requests.
	for i, req := range requests {
		queryReq := queryRequests[i]

		// Check for errors first.
		if err, hasError := queryErrors[queryReq]; hasError {
			if e.verbose && e.logger != nil {
				e.logger.Warn("api_call_failed",
					"provider", req.Provider,
					"service", req.Service,
					"sku", req.SKU,
					"region", req.Region,
					"error", err.Error(),
				)
			}

			// Return not found, but don't fail.
			results[req] = &Result{
				Found:  false,
				Source: SourceUnknown,
			}
			continue
		}

		// Check for successful result.
		result, ok := queryResults[queryReq]
		if !ok || result == nil {
			if e.verbose && e.logger != nil {
				e.logger.Warn("api_call_no_result",
					"provider", req.Provider,
					"service", req.Service,
					"sku", req.SKU,
					"region", req.Region,
				)
			}

			results[req] = &Result{
				Found:  false,
				Source: SourceUnknown,
			}
			continue
		}

		// Extract price from result.
		listPrice := result.Price.Amount
		listUnit := result.Price.Unit

		// Check custom pricing if configured.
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

				// Log price returned if verbose.
				if e.verbose && e.logger != nil {
					priceStr := formatPriceForDisplay(matchResult.Price, customUnit)
					e.logger.Info("price_returned",
						"provider", req.Provider,
						"service", req.Service,
						"sku", req.SKU,
						"region", req.Region,
						"price", matchResult.Price,
						"unit", customUnit,
						"price_display", priceStr,
						"source", "custom",
					)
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
					Source: SourceCache, // Custom pricing uses cache source
					Found:  true,
				}
				continue
			}
		}

		// Log price returned if verbose.
		if e.verbose && e.logger != nil {
			priceStr := formatPriceForDisplay(listPrice, listUnit)
			e.logger.Info("price_returned",
				"provider", req.Provider,
				"service", req.Service,
				"sku", req.SKU,
				"region", req.Region,
				"price", listPrice,
				"unit", listUnit,
				"price_display", priceStr,
				"source", "api",
			)
		}

		// Return list price.
		results[req] = &Result{
			Price: pricing.Price{
				Provider: string(req.Provider),
				Service:  req.Service,
				SKU:      req.SKU,
				Region:   req.Region,
				Amount:   listPrice,
				Unit:     listUnit,
			},
			Source: SourceAPI,
			Found:  true,
		}
	}

	return results, nil
}

// formatPriceForDisplay formats a price for display in logs.
func formatPriceForDisplay(price float64, unit string) string {
	if price == 0 {
		return "$0.00"
	}

	// Format based on unit.
	switch unit {
	case "Hrs", "Hours", "1 Hour":
		// Calculate monthly cost (730 hours per month).
		monthly := price * 730
		return fmt.Sprintf("$%.4f/%s ($%.2f/month)", price, unit, monthly)
	case "GB-Mo", "GB-Month", "1 GB-Month":
		return fmt.Sprintf("$%.4f/%s", price, unit)
	default:
		return fmt.Sprintf("$%.4f/%s", price, unit)
	}
}
