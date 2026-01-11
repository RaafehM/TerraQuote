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

// BigQueryHandler handles cost estimation for Google BigQuery datasets and tables.
// Note: Most BigQuery costs are usage-based (storage, queries, streaming inserts).
// For MVP, this handler provides a placeholder estimate.
type BigQueryHandler struct {
	*handlers.BaseHandler
}

// NewBigQueryHandler creates a new BigQuery handler.
func NewBigQueryHandler() *BigQueryHandler {
	return &BigQueryHandler{
		BaseHandler: handlers.NewBaseHandler(
			"google_bigquery_dataset",
			[]string{"location"},
		),
	}
}

// EstimateCost estimates the monthly cost for a BigQuery dataset.
// Most BigQuery costs are usage-based (storage, queries, streaming inserts),
// so this provides a placeholder estimate noting that usage-based modeling is required.
func (h *BigQueryHandler) EstimateCost(ctx context.Context, resourceConfig map[string]interface{}, lookupEngine *lookup.Engine) (*handlers.Estimate, error) {
	// Extract location.
	location := h.extractLocation(resourceConfig)
	if location == "" {
		location = "us-central1" // Default region
	}

	// Extract dataset ID for reference.
	datasetID := h.extractDatasetID(resourceConfig)

	// Try to look up base pricing (if available).
	req := lookup.Request{
		Provider: pricing.ProviderGCP,
		Service:  "bigquery",
		SKU:      "dataset",
		Region:   location,
	}

	result, err := lookupEngine.Lookup(ctx, req)
	if err != nil {
		// Return placeholder estimate with usage-based note.
		return &handlers.Estimate{
			Cost:       0,
			Confidence: handlers.ConfidenceUnknown,
			Source:     lookup.SourceUnknown,
			Details:    fmt.Sprintf("BigQuery pricing lookup error: %v. Note: Most BigQuery costs are usage-based (storage, queries, streaming inserts) and require usage-based modeling.", err),
		}, nil
	}

	if !result.Found {
		// Return placeholder estimate noting usage-based costs.
		details := fmt.Sprintf("BigQuery Dataset - Location: %s", location)
		if datasetID != "" {
			details = fmt.Sprintf("BigQuery Dataset: %s, Location: %s", datasetID, location)
		}
		details += ". Note: Most BigQuery costs are usage-based (storage, queries, streaming inserts). Provide a usage profile with --usage-profile or --usage-file to estimate usage costs"

		return &handlers.Estimate{
			Cost:       0, // Placeholder - requires usage data
			Confidence: handlers.ConfidenceUnknown,
			Source:     lookup.SourceUnknown,
			Details:    details,
		}, nil
	}

	// If pricing is found, calculate monthly cost.
	// This would typically be a base cost, with usage costs handled separately.
	monthlyCost := h.calculateMonthlyCost(result.Price.Amount, result.Price.Unit)

	confidence := handlers.ConfidenceEstimate // Even with pricing, usage costs are unknown
	if result.Source == lookup.SourceUnknown {
		confidence = handlers.ConfidenceUnknown
	}

	details := fmt.Sprintf("BigQuery Dataset - Location: %s. Base cost only - usage costs (storage, queries, streaming inserts) require a usage profile. Use --usage-profile or --usage-file to estimate usage costs", location)
	if datasetID != "" {
		details = fmt.Sprintf("BigQuery Dataset: %s, Location: %s. Base cost only - usage costs (storage, queries, streaming inserts) require a usage profile. Use --usage-profile or --usage-file to estimate usage costs", datasetID, location)
	}

	return &handlers.Estimate{
		Cost:       monthlyCost,
		Confidence: confidence,
		Source:     result.Source,
		Details:    details,
	}, nil
}

// extractDatasetID extracts the dataset ID from the configuration.
func (h *BigQueryHandler) extractDatasetID(resourceConfig map[string]interface{}) string {
	// Try dataset_id attribute.
	if datasetID, ok := getStringValue(resourceConfig, "dataset_id"); ok && datasetID != "" {
		return datasetID
	}

	// Try dataset_id in the resource name (if available).
	if name, ok := getStringValue(resourceConfig, "name"); ok && name != "" {
		return name
	}

	return ""
}

// extractLocation extracts the GCP location from the resource configuration.
func (h *BigQueryHandler) extractLocation(resourceConfig map[string]interface{}) string {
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

// calculateMonthlyCost calculates the monthly cost based on hourly pricing.
func (h *BigQueryHandler) calculateMonthlyCost(amount float64, unit string) float64 {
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
