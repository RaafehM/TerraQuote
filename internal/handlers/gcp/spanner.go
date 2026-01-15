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

// SpannerHandler handles cost estimation for Google Cloud Spanner instances.
// Spanner uses node-based pricing + storage costs.
type SpannerHandler struct {
	*handlers.BaseHandler
}

// NewSpannerHandler creates a new Spanner instance handler.
func NewSpannerHandler() *SpannerHandler {
	return &SpannerHandler{
		BaseHandler: handlers.NewBaseHandler(
			"google_spanner_instance",
			[]string{"config", "num_nodes", "region"},
		),
	}
}

// EstimateCost estimates the monthly cost for a Spanner instance.
// Spanner charges per node per hour + storage costs.
func (h *SpannerHandler) EstimateCost(ctx context.Context, resourceConfig map[string]interface{}, lookupEngine *lookup.Engine) (*handlers.Estimate, error) {
	// Extract config (regional vs multi-regional).
	config, ok := getStringValue(resourceConfig, "config")
	if !ok || config == "" {
		return &handlers.Estimate{
			Cost:       0,
			Confidence: handlers.ConfidenceUnknown,
			Source:     lookup.SourceUnknown,
			Details:    "missing required attribute: config",
		}, nil
	}

	// Extract node count.
	numNodes, ok := getIntValue(resourceConfig, "num_nodes")
	if !ok || numNodes <= 0 {
		return &handlers.Estimate{
			Cost:       0,
			Confidence: handlers.ConfidenceUnknown,
			Source:     lookup.SourceUnknown,
			Details:    "missing or invalid num_nodes attribute",
		}, nil
	}

	// Extract region (from config or directly).
	region := h.extractRegion(resourceConfig, config)
	if region == "" {
		region = "us-central1" // Default region
	}

	// Build SKU for lookup: spanner-{config}
	sku := fmt.Sprintf("spanner-%s", config)

	// Build lookup request.
	req := lookup.Request{
		Provider: pricing.ProviderGCP,
		Service:  "spanner",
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
			Details:    fmt.Sprintf("pricing not found for Spanner config %s in region %s", config, region),
		}, nil
	}

	// Calculate monthly cost: (node_price × num_nodes × hours_per_month)
	monthlyCost := h.calculateMonthlyCost(result.Price.Amount, result.Price.Unit) * float64(numNodes)

	confidence := handlers.ConfidenceExact
	if result.Source == lookup.SourceUnknown {
		confidence = handlers.ConfidenceEstimate
	}

	details := fmt.Sprintf("Spanner Instance - Config: %s, Nodes: %d, Region: %s. Note: Storage costs are usage-based", config, numNodes, region)

	return &handlers.Estimate{
		Cost:       monthlyCost,
		Confidence: confidence,
		Source:     result.Source,
		Details:    details,
	}, nil
}

// UsageCostKeys returns the list of usage cost keys that this resource supports.
func (h *SpannerHandler) UsageCostKeys() []string {
	return []string{"storage_gb"}
}

// extractRegion extracts the GCP region from the resource configuration or config name.
func (h *SpannerHandler) extractRegion(resourceConfig map[string]interface{}, config string) string {
	// Try region attribute first.
	if region, ok := getStringValue(resourceConfig, "region"); ok && region != "" {
		return normalizeRegion(region)
	}

	// Try to extract region from config name (e.g., "regional-us-central1").
	if strings.Contains(config, "regional-") {
		parts := strings.Split(config, "regional-")
		if len(parts) > 1 {
			return normalizeRegion(parts[1])
		}
	}

	// Try provider config.
	if provider, ok := resourceConfig["provider"].(map[string]interface{}); ok {
		if region, ok := getStringValue(provider, "region"); ok && region != "" {
			return normalizeRegion(region)
		}
	}

	return ""
}

// calculateMonthlyCost calculates the monthly cost based on hourly pricing.
func (h *SpannerHandler) calculateMonthlyCost(amount float64, unit string) float64 {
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
