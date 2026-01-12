// Package azure provides Azure resource handlers for cost estimation.
package azure

import (
	"context"
	"fmt"

	"github.com/raafeh/terraquote/internal/handlers"
	"github.com/raafeh/terraquote/internal/pricing"
	"github.com/raafeh/terraquote/internal/pricing/lookup"
)

// RedisCacheHandler handles cost estimation for Azure Cache for Redis.
// Redis Cache uses tier-based pricing (Basic, Standard, Premium) with capacity levels.
type RedisCacheHandler struct {
	*handlers.BaseHandler
}

// NewRedisCacheHandler creates a new Redis Cache handler.
func NewRedisCacheHandler() *RedisCacheHandler {
	return &RedisCacheHandler{
		BaseHandler: handlers.NewBaseHandler(
			"azurerm_redis_cache",
			[]string{"sku_name", "family", "capacity", "location"},
		),
	}
}

// EstimateCost estimates the monthly cost for an Azure Cache for Redis.
// The cost is determined by the SKU name, family, capacity, and location.
func (h *RedisCacheHandler) EstimateCost(ctx context.Context, resourceConfig map[string]interface{}, lookupEngine *lookup.Engine) (*handlers.Estimate, error) {
	// Extract location.
	location := h.extractLocation(resourceConfig)
	if location == "" {
		location = "eastus" // Default location
	}

	// Extract SKU name (Basic, Standard, Premium).
	skuName, ok := getStringValue(resourceConfig, "sku_name")
	if !ok || skuName == "" {
		return &handlers.Estimate{
			Cost:       0,
			Confidence: handlers.ConfidenceUnknown,
			Source:     lookup.SourceUnknown,
			Details:    "missing required attribute: sku_name",
		}, nil
	}

	// Extract family (C, P).
	family, ok := getStringValue(resourceConfig, "family")
	if !ok || family == "" {
		family = "C" // Default family
	}

	// Extract capacity (0, 1, 2, 3, 4, 5, 6).
	capacity, ok := getIntValue(resourceConfig, "capacity")
	if !ok || capacity < 0 {
		capacity = 1 // Default capacity
	}

	// Build SKU for lookup: {sku_name}-{family}-{capacity}
	sku := fmt.Sprintf("%s-%s-%d", skuName, family, capacity)

	// Build lookup request for Redis Cache pricing.
	req := lookup.Request{
		Provider: pricing.ProviderAzure,
		Service:  "redis",
		SKU:      sku,
		Region:   location,
	}

	// Look up pricing.
	result, err := lookupEngine.Lookup(ctx, req)
	if err != nil {
		return &handlers.Estimate{
			Cost:       0,
			Confidence: handlers.ConfidenceUnknown,
			Source:     lookup.SourceUnknown,
			Details:    fmt.Sprintf("pricing lookup error: %v", err),
		}, nil
	}

	if !result.Found {
		return &handlers.Estimate{
			Cost:       0,
			Confidence: handlers.ConfidenceUnknown,
			Source:     lookup.SourceUnknown,
			Details:    fmt.Sprintf("pricing not found for Redis Cache SKU %s in location %s", sku, location),
		}, nil
	}

	// Calculate monthly cost.
	monthlyCost := calculateMonthlyCost(result.Price.Amount, result.Price.Unit)

	confidence := handlers.ConfidenceExact
	if result.Source == lookup.SourceUnknown {
		confidence = handlers.ConfidenceEstimate
	}

	details := fmt.Sprintf("Redis Cache - SKU: %s, Family: %s, Capacity: %d, Location: %s", skuName, family, capacity, location)

	return &handlers.Estimate{
		Cost:       monthlyCost,
		Confidence: confidence,
		Source:     result.Source,
		Details:    details,
	}, nil
}

// extractLocation extracts the Azure location (region) from the resource configuration.
func (h *RedisCacheHandler) extractLocation(resourceConfig map[string]interface{}) string {
	// Try location attribute first.
	if location, ok := getStringValue(resourceConfig, "location"); ok && location != "" {
		return normalizeLocation(location)
	}

	// Try provider config.
	if provider, ok := resourceConfig["provider"].(map[string]interface{}); ok {
		if location, ok := getStringValue(provider, "location"); ok && location != "" {
			return normalizeLocation(location)
		}
	}

	return ""
}
