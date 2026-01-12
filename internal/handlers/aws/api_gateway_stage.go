// Package aws provides AWS resource handlers for cost estimation.
package aws

import (
	"context"
	"fmt"
	"strings"

	"github.com/raafeh/terraquote/internal/handlers"
	"github.com/raafeh/terraquote/internal/pricing/lookup"
)

// APIGatewayStageHandler handles cost estimation for AWS API Gateway Stage.
// API Gateway Stage costs are similar to the parent API Gateway (requests + cache).
type APIGatewayStageHandler struct {
	*handlers.BaseHandler
}

// NewAPIGatewayStageHandler creates a new API Gateway Stage handler.
func NewAPIGatewayStageHandler() *APIGatewayStageHandler {
	return &APIGatewayStageHandler{
		BaseHandler: handlers.NewBaseHandlerWithUsageCostKeys(
			"aws_api_gateway_stage",
			[]string{"region"},
			[]string{"requests", "cache_size_gb"},
		),
	}
}

// EstimateCost estimates the monthly cost for an AWS API Gateway Stage.
// Base cost is $0 (costs are handled at the API level).
// This handler primarily tracks cache configuration if present.
func (h *APIGatewayStageHandler) EstimateCost(ctx context.Context, resourceConfig map[string]interface{}, lookupEngine *lookup.Engine) (*handlers.Estimate, error) {
	// Extract region.
	region := h.extractRegion(resourceConfig)
	if region == "" {
		region = "us-east-1"
	}

	// Check for cache configuration at stage level.
	hasCache := h.hasCache(resourceConfig)

	// Calculate base cost (typically $0 for stage).
	var baseCost float64 = 0

	// Add cache cost if configured at stage level.
	if hasCache {
		cacheCost := h.estimateCacheCost(resourceConfig)
		baseCost += cacheCost
	}

	// Determine confidence.
	confidence := handlers.ConfidenceExact
	if hasCache {
		confidence = handlers.ConfidenceEstimate
	}

	details := fmt.Sprintf("API Gateway Stage, Region: %s (costs are primarily handled at API level, requests and cache costs are usage-based)", region)
	if hasCache {
		details += " - cache configured at stage level"
	}

	return &handlers.Estimate{
		Cost:       baseCost,
		Confidence: confidence,
		Source:     lookup.SourceBundled,
		Details:    details,
	}, nil
}

// hasCache checks if API Gateway Stage has cache configured.
func (h *APIGatewayStageHandler) hasCache(resourceConfig map[string]interface{}) bool {
	// Check for cache_cluster_enabled or cache_cluster_size.
	if enabled, ok := getStringValue(resourceConfig, "cache_cluster_enabled"); ok {
		return strings.ToLower(enabled) == "true"
	}

	if size, ok := getStringValue(resourceConfig, "cache_cluster_size"); ok {
		return size != "" && size != "0"
	}

	return false
}

// estimateCacheCost estimates cache costs based on configuration.
func (h *APIGatewayStageHandler) estimateCacheCost(resourceConfig map[string]interface{}) float64 {
	// Try to extract cache size.
	var cacheSizeGB float64 = 0.5 // Default to 0.5GB

	if size, ok := getStringValue(resourceConfig, "cache_cluster_size"); ok {
		if val, err := parseCacheSize(size); err == nil {
			cacheSizeGB = val
		}
	}

	// Cache costs: ~$0.020 per GB-hour = ~$14.60 per GB-month
	return cacheSizeGB * 14.60
}

// extractRegion extracts the AWS region from the resource configuration.
func (h *APIGatewayStageHandler) extractRegion(resourceConfig map[string]interface{}) string {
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
