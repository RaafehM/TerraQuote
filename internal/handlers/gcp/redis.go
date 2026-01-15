// Package gcp provides GCP resource handlers for cost estimation.
package gcp

import (
	"context"
	"fmt"
	"strings"

	"github.com/raafeh/terraquote/internal/handlers"
	"github.com/raafeh/terraquote/internal/pricing"
	"github.com/raafeh/terraquote/internal/pricing/lookup"
)

// RedisHandler handles cost estimation for Google Cloud Memorystore for Redis instances.
// Redis uses tier-based pricing with memory size.
type RedisHandler struct {
	*handlers.BaseHandler
}

// NewRedisHandler creates a new Redis instance handler.
func NewRedisHandler() *RedisHandler {
	return &RedisHandler{
		BaseHandler: handlers.NewBaseHandler(
			"google_redis_instance",
			[]string{"tier", "memory_size_gb", "region"},
		),
	}
}

// EstimateCost estimates the monthly cost for a Redis instance.
// Redis charges per instance per hour + memory costs.
func (h *RedisHandler) EstimateCost(ctx context.Context, resourceConfig map[string]interface{}, lookupEngine *lookup.Engine) (*handlers.Estimate, error) {
	// Extract tier (BASIC, STANDARD_HA).
	tier, ok := getStringValue(resourceConfig, "tier")
	if !ok || tier == "" {
		tier = "BASIC" // Default tier
	}
	tier = strings.ToUpper(tier)

	// Extract memory size.
	memorySizeGB, ok := getIntValue(resourceConfig, "memory_size_gb")
	if !ok || memorySizeGB <= 0 {
		return &handlers.Estimate{
			Cost:       0,
			Confidence: handlers.ConfidenceUnknown,
			Source:     lookup.SourceUnknown,
			Details:    "missing or invalid memory_size_gb attribute",
		}, nil
	}

	// Extract region.
	region := h.extractRegion(resourceConfig)
	if region == "" {
		region = "us-central1" // Default region
	}

	// Build SKU for lookup: redis-{tier}
	sku := fmt.Sprintf("redis-%s", tier)

	// Build lookup request.
	req := lookup.Request{
		Provider: pricing.ProviderGCP,
		Service:  "redis",
		SKU:      sku,
		Region:   region,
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
			Details:    fmt.Sprintf("pricing not found for Redis tier %s in region %s", tier, region),
		}, nil
	}

	// Calculate monthly cost: (instance_price × hours_per_month) + (memory_gb × memory_price)
	instanceMonthlyCost := h.calculateMonthlyCost(result.Price.Amount, result.Price.Unit)

	// For memory costs, we'd need a separate lookup, but for MVP we'll use the instance cost.
	// Memory costs can be added via usage profiles.
	monthlyCost := instanceMonthlyCost

	confidence := handlers.ConfidenceExact
	if result.Source == lookup.SourceUnknown {
		confidence = handlers.ConfidenceEstimate
	}

	details := fmt.Sprintf("Redis Instance - Tier: %s, Memory: %d GB, Region: %s. Note: Memory costs may be additional", tier, memorySizeGB, region)

	return &handlers.Estimate{
		Cost:       monthlyCost,
		Confidence: confidence,
		Source:     result.Source,
		Details:    details,
	}, nil
}

// UsageCostKeys returns the list of usage cost keys that this resource supports.
func (h *RedisHandler) UsageCostKeys() []string {
	return []string{"memory_gb"}
}

// extractRegion extracts the GCP region from the resource configuration.
func (h *RedisHandler) extractRegion(resourceConfig map[string]interface{}) string {
	// Try region attribute first.
	if region, ok := getStringValue(resourceConfig, "region"); ok && region != "" {
		return normalizeRegion(region)
	}

	// Try location attribute.
	if location, ok := getStringValue(resourceConfig, "location"); ok && location != "" {
		return normalizeRegion(location)
	}

	// Try provider config.
	if provider, ok := resourceConfig["provider"].(map[string]interface{}); ok {
		if region, ok := getStringValue(provider, "region"); ok && region != "" {
			return normalizeRegion(region)
		}
		if location, ok := getStringValue(provider, "location"); ok && location != "" {
			return normalizeRegion(location)
		}
	}

	return ""
}

// calculateMonthlyCost calculates the monthly cost based on hourly pricing.
func (h *RedisHandler) calculateMonthlyCost(amount float64, unit string) float64 {
	unit = strings.ToLower(unit)

	// Handle per-second pricing first.
	if strings.Contains(unit, "/s") || strings.Contains(unit, "sec") || strings.Contains(unit, "second") {
		if !strings.Contains(unit, "request") {
			return amount * 2592000
		}
	}

	// Handle monthly pricing.
	if strings.Contains(unit, "mo") || strings.Contains(unit, "month") {
		return amount
	}

	// Handle hourly pricing.
	if strings.Contains(unit, "h") && !strings.Contains(unit, "/s") && !strings.Contains(unit, "month") && !strings.Contains(unit, "mo") {
		return amount * 730
	}

	// Default: assume hourly if unit is unclear
	return amount * 730
}
