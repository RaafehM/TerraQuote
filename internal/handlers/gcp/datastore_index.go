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

// DatastoreIndexHandler handles cost estimation for Google Cloud Datastore indexes.
// Datastore indexes have per-index pricing.
type DatastoreIndexHandler struct {
	*handlers.BaseHandler
}

// NewDatastoreIndexHandler creates a new Datastore Index handler.
func NewDatastoreIndexHandler() *DatastoreIndexHandler {
	return &DatastoreIndexHandler{
		BaseHandler: handlers.NewBaseHandler(
			"google_datastore_index",
			[]string{"project", "location"},
		),
	}
}

// EstimateCost estimates the monthly cost for a Datastore index.
// Datastore indexes have per-index monthly pricing.
func (h *DatastoreIndexHandler) EstimateCost(ctx context.Context, resourceConfig map[string]interface{}, lookupEngine *lookup.Engine) (*handlers.Estimate, error) {
	// Extract location.
	location := h.extractLocation(resourceConfig)
	if location == "" {
		location = "us-central" // Default location
	}

	// Build lookup request.
	req := lookup.Request{
		Provider: pricing.ProviderGCP,
		Service:  "datastore",
		SKU:      "Index",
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
			Details:    fmt.Sprintf("Datastore index pricing requires usage-based modeling. Location: %s. Provide a usage profile with --usage-profile or --usage-file", location),
		}, nil
	}

	// Calculate monthly cost: (indexes × price_per_index_month)
	// Default to 1 index if not specified in usage profile.
	monthlyCost := h.calculateMonthlyCost(result.Price.Amount, result.Price.Unit)

	confidence := handlers.ConfidenceExact
	if result.Source == lookup.SourceUnknown {
		confidence = handlers.ConfidenceEstimate
	}

	details := fmt.Sprintf("Datastore Index - Location: %s. Note: Cost is per index per month. Provide usage profile with 'indexes' key for accurate estimation", location)

	return &handlers.Estimate{
		Cost:       monthlyCost, // Per index per month
		Confidence: confidence,
		Source:     result.Source,
		Details:    details,
	}, nil
}

// UsageCostKeys returns the list of usage cost keys that this resource supports.
func (h *DatastoreIndexHandler) UsageCostKeys() []string {
	return []string{"indexes"}
}

// extractLocation extracts the GCP location from the resource configuration.
func (h *DatastoreIndexHandler) extractLocation(resourceConfig map[string]interface{}) string {
	// Try location attribute first.
	if location, ok := getStringValue(resourceConfig, "location"); ok && location != "" {
		return normalizeRegion(location)
	}

	// Try provider config.
	if provider, ok := resourceConfig["provider"].(map[string]interface{}); ok {
		if location, ok := getStringValue(provider, "location"); ok && location != "" {
			return normalizeRegion(location)
		}
		if region, ok := getStringValue(provider, "region"); ok && region != "" {
			return normalizeRegion(region)
		}
	}

	return ""
}

// calculateMonthlyCost calculates the monthly cost based on the price unit.
func (h *DatastoreIndexHandler) calculateMonthlyCost(amount float64, unit string) float64 {
	unit = strings.ToLower(unit)

	// Handle monthly pricing.
	if strings.Contains(unit, "mo") || strings.Contains(unit, "month") {
		return amount
	}

	// Handle hourly pricing.
	if strings.Contains(unit, "h") && !strings.Contains(unit, "/s") && !strings.Contains(unit, "month") && !strings.Contains(unit, "mo") {
		return amount * 730
	}

	// Default: assume monthly if unit is unclear
	return amount
}
