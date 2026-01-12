// Package aws provides AWS resource handlers for cost estimation.
package aws

import (
	"context"
	"fmt"
	"strings"

	"github.com/raafeh/terraquote/internal/handlers"
	"github.com/raafeh/terraquote/internal/pricing"
	"github.com/raafeh/terraquote/internal/pricing/lookup"
)

// APIGatewayHandler handles cost estimation for AWS API Gateway REST API.
// API Gateway has request-based pricing with a free tier (first 1M requests/month).
type APIGatewayHandler struct {
	*handlers.BaseHandler
}

// NewAPIGatewayHandler creates a new API Gateway handler.
func NewAPIGatewayHandler() *APIGatewayHandler {
	return &APIGatewayHandler{
		BaseHandler: handlers.NewBaseHandlerWithUsageCostKeys(
			"aws_api_gateway_rest_api",
			[]string{"region"},
			[]string{"requests", "cache_size_gb"},
		),
	}
}

// EstimateCost estimates the monthly cost for an AWS API Gateway REST API.
// Base cost is $0 (free tier covers first 1M requests/month).
// Actual costs depend on request volume and cache size.
func (h *APIGatewayHandler) EstimateCost(ctx context.Context, resourceConfig map[string]interface{}, lookupEngine *lookup.Engine) (*handlers.Estimate, error) {
	// Extract region.
	region := h.extractRegion(resourceConfig)
	if region == "" {
		region = "us-east-1"
	}

	// Check for cache configuration.
	hasCache := h.hasCache(resourceConfig)

	// Build lookup request for API Gateway base pricing.
	req := lookup.Request{
		Provider: pricing.ProviderAWS,
		Service:  "apigateway",
		SKU:      "rest-api",
		Region:   region,
	}

	// Look up pricing (though base cost is typically $0).
	result, err := lookupEngine.Lookup(ctx, req)
	if err != nil {
		return &handlers.Estimate{
			Cost:       0,
			Confidence: handlers.ConfidenceExact,
			Source:     lookup.SourceBundled,
			Details:    "API Gateway REST API - base cost is $0 (first 1M requests/month free, additional requests and cache costs are usage-based)",
		}, nil
	}

	// Calculate base cost (typically $0 for REST API).
	var baseCost float64
	if result.Found {
		baseCost = h.calculateMonthlyCost(result.Price.Amount, result.Price.Unit)
	} else {
		baseCost = 0 // REST API has no base cost
	}

	// Add cache cost if configured.
	if hasCache {
		// Cache costs are typically $0.020 per GB-hour, but we'll estimate based on cache size.
		// This is a rough estimate; actual cache costs depend on usage.
		cacheCost := h.estimateCacheCost(resourceConfig)
		baseCost += cacheCost
	}

	// Determine confidence.
	confidence := handlers.ConfidenceExact
	if hasCache {
		// Cache costs are usage-based, so confidence is lower.
		confidence = handlers.ConfidenceEstimate
	}

	details := fmt.Sprintf("API Gateway REST API, Region: %s (first 1M requests/month free, additional requests and cache costs are usage-based)", region)
	if hasCache {
		details += " - cache configured"
	}

	return &handlers.Estimate{
		Cost:       baseCost,
		Confidence: confidence,
		Source:     lookup.SourceBundled,
		Details:    details,
	}, nil
}

// hasCache checks if API Gateway has cache configured.
func (h *APIGatewayHandler) hasCache(resourceConfig map[string]interface{}) bool {
	// Check for cache_cluster_enabled or cache_cluster_size.
	if enabled, ok := getStringValue(resourceConfig, "cache_cluster_enabled"); ok {
		return strings.ToLower(enabled) == "true"
	}

	if size, ok := getStringValue(resourceConfig, "cache_cluster_size"); ok {
		return size != "" && size != "0"
	}

	// Check nested endpoint_configuration.
	if endpointConfig, ok := resourceConfig["endpoint_configuration"].(map[string]interface{}); ok {
		if cacheEnabled, ok := getStringValue(endpointConfig, "cache_cluster_enabled"); ok {
			return strings.ToLower(cacheEnabled) == "true"
		}
	}

	return false
}

// estimateCacheCost estimates cache costs based on configuration.
func (h *APIGatewayHandler) estimateCacheCost(resourceConfig map[string]interface{}) float64 {
	// Try to extract cache size.
	var cacheSizeGB float64 = 0.5 // Default to 0.5GB

	if size, ok := getStringValue(resourceConfig, "cache_cluster_size"); ok {
		// Cache size is typically "0.5", "1.6", "6.1", "13.5", "28.4", "58.2", "118", "237"
		// We'll try to parse it.
		if val, err := parseCacheSize(size); err == nil {
			cacheSizeGB = val
		}
	}

	// Cache costs: ~$0.020 per GB-hour = ~$14.60 per GB-month
	return cacheSizeGB * 14.60
}

// extractRegion extracts the AWS region from the resource configuration.
func (h *APIGatewayHandler) extractRegion(resourceConfig map[string]interface{}) string {
	if region, ok := getStringValue(resourceConfig, "region"); ok && region != "" {
		return normalizeRegion(region)
	}

	if provider, ok := resourceConfig["provider"].(map[string]interface{}); ok {
		if region, ok := getStringValue(provider, "region"); ok && region != "" {
			return normalizeRegion(region)
		}
	}

	return ""
}

// calculateMonthlyCost calculates the monthly cost based on the hourly price and unit.
func (h *APIGatewayHandler) calculateMonthlyCost(amount float64, unit string) float64 {
	unit = strings.ToLower(unit)

	if strings.Contains(unit, "hr") || strings.Contains(unit, "hour") {
		return amount * 730
	}

	if strings.Contains(unit, "mo") || strings.Contains(unit, "month") {
		return amount
	}

	return amount
}

// parseCacheSize attempts to parse a cache size string as a float64.
func parseCacheSize(s string) (float64, error) {
	// Remove common suffixes and parse.
	s = strings.TrimSpace(strings.ToLower(s))
	s = strings.TrimSuffix(s, "gb")
	s = strings.TrimSpace(s)

	var val float64
	_, err := fmt.Sscanf(s, "%f", &val)
	return val, err
}
