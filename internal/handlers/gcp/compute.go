// Package gcp provides GCP resource handlers for cost estimation.
package gcp

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/raafeh/terraquote/internal/handlers"
	"github.com/raafeh/terraquote/internal/pricing"
	"github.com/raafeh/terraquote/internal/pricing/lookup"
)

// ComputeHandler handles cost estimation for GCP Compute Engine instances.
type ComputeHandler struct {
	*handlers.BaseHandler
}

// NewComputeHandler creates a new GCP Compute Engine handler.
func NewComputeHandler() *ComputeHandler {
	return &ComputeHandler{
		BaseHandler: handlers.NewBaseHandler(
			"google_compute_instance",
			[]string{"machine_type", "zone"},
		),
	}
}

// EstimateCost estimates the monthly cost for a GCP Compute Engine instance.
// It extracts the machine type and zone/region from the resource configuration.
// and looks up pricing from the lookup engine.
func (h *ComputeHandler) EstimateCost(ctx context.Context, resourceConfig map[string]interface{}, lookupEngine *lookup.Engine) (*handlers.Estimate, error) {
	// Extract machine type.
	machineType, ok := getStringValue(resourceConfig, "machine_type")
	if !ok || machineType == "" {
		return &handlers.Estimate{
			Cost:       0,
			Confidence: handlers.ConfidenceUnknown,
			Source:     lookup.SourceUnknown,
			Details:    "missing required attribute: machine_type",
		}, nil
	}

	// Extract zone/region.
	region := h.extractRegion(resourceConfig)
	if region == "" {
		// Default to us-central1 if region cannot be determined.
		region = "us-central1"
	}

	// Build lookup request.
	// GCP Compute Engine pricing uses service="compute", SKU=machineType, Region=region.
	req := lookup.Request{
		Provider: pricing.ProviderGCP,
		Service:  "compute",
		SKU:      machineType,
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
			Details:    fmt.Sprintf("pricing not found for machine type %s in region %s", machineType, region),
		}, nil
	}

	// Calculate monthly cost based on unit.
	monthlyCost := h.calculateMonthlyCost(result.Price.Amount, result.Price.Unit)

	// Determine confidence based on source.
	confidence := handlers.ConfidenceExact
	if result.Source == lookup.SourceUnknown {
		confidence = handlers.ConfidenceUnknown
	}

	details := fmt.Sprintf("Machine Type: %s, Region: %s", machineType, region)

	return &handlers.Estimate{
		Cost:       monthlyCost,
		Confidence: confidence,
		Source:     result.Source,
		Details:    details,
	}, nil
}

// extractRegion extracts the GCP region from the resource configuration.
// It checks multiple possible locations: zone, region, provider config.
// Zones are like "us-central1-a" and need to be converted to regions like "us-central1".
func (h *ComputeHandler) extractRegion(resourceConfig map[string]interface{}) string {
	// Try zone attribute first (most common).
	if zone, ok := getStringValue(resourceConfig, "zone"); ok && zone != "" {
		return normalizeZoneToRegion(zone)
	}

	// Try region attribute.
	if region, ok := getStringValue(resourceConfig, "region"); ok && region != "" {
		return normalizeRegion(region)
	}

	// Try provider config (nested structure).
	if provider, ok := resourceConfig["provider"].(map[string]interface{}); ok {
		if zone, ok := getStringValue(provider, "zone"); ok && zone != "" {
			return normalizeZoneToRegion(zone)
		}
		if region, ok := getStringValue(provider, "region"); ok && region != "" {
			return normalizeRegion(region)
		}
	}

	return ""
}

// normalizeZoneToRegion converts a GCP zone (e.g., "us-central1-a") to a region (e.g., "us-central1").
func normalizeZoneToRegion(zone string) string {
	zone = strings.TrimSpace(zone)

	// Zones are typically in format "region-zone" where zone is a single letter.
	// e.g., "us-central1-a", "europe-west1-b"
	// Find the last dash and remove everything after it.
	lastDash := strings.LastIndex(zone, "-")
	if lastDash > 0 {
		// Check if the part after the dash is a single letter (zone identifier).
		if lastDash+1 < len(zone) && len(zone[lastDash+1:]) == 1 {
			return zone[:lastDash]
		}
	}

	// If it doesn't match the pattern, return as-is (might already be a region).
	return zone
}

// normalizeRegion normalizes GCP region codes.
// Handles variations like "us-central1", "US-CENTRAL1", etc.
func normalizeRegion(region string) string {
	region = strings.ToLower(strings.TrimSpace(region))

	// GCP regions are already in standard format (e.g., "us-central1", "europe-west1")
	// Just ensure lowercase and return.
	return region
}

// calculateMonthlyCost calculates the monthly cost based on the hourly price and unit.
// Handles different unit types: "h" (hourly), "GiBy-mo" (monthly), etc.
func (h *ComputeHandler) calculateMonthlyCost(amount float64, unit string) float64 {
	unit = strings.ToLower(unit)

	// Handle per-second pricing first (check for "/s" or "1/s" format).
	// This must be checked before hourly to avoid false matches.
	if strings.Contains(unit, "/s") || strings.Contains(unit, "sec") || strings.Contains(unit, "second") {
		if !strings.Contains(unit, "request") {
			// Convert per-second to monthly: seconds per month = 2,592,000
			return amount * 2592000
		}
	}

	// Handle monthly pricing.
	if strings.Contains(unit, "mo") || strings.Contains(unit, "month") {
		return amount
	}

	// Handle hourly pricing (most common for GCP Compute Engine).
	// GCP uses "h" or "hour" for hourly pricing.
	// Check for "h" but ensure it's not part of "/s" (already handled above).
	if strings.Contains(unit, "h") && !strings.Contains(unit, "/s") && !strings.Contains(unit, "month") && !strings.Contains(unit, "mo") {
		// Convert hourly to monthly: hours per month = 730 (average)
		return amount * 730
	}

	// Default: assume hourly if unit is unclear
	return amount * 730
}

// getStringValue safely extracts a string value from a map.
// Handles nested maps and type conversions.
func getStringValue(m map[string]interface{}, key string) (string, bool) {
	value, ok := m[key]
	if !ok {
		return "", false
	}

	switch v := value.(type) {
	case string:
		return v, true
	case *string:
		if v != nil {
			return *v, true
		}
		return "", false
	case float64:
		// Handle numeric values that might be stored as numbers.
		return strconv.FormatFloat(v, 'f', -1, 64), true
	case int:
		return strconv.Itoa(v), true
	case int64:
		return strconv.FormatInt(v, 10), true
	default:
		return "", false
	}
}

// getIntValue safely extracts an integer value from a map.
// Handles type conversions from various numeric types.
func getIntValue(m map[string]interface{}, key string) (int, bool) {
	value, ok := m[key]
	if !ok {
		return 0, false
	}

	switch v := value.(type) {
	case int:
		return v, true
	case int64:
		return int(v), true
	case float64:
		return int(v), true
	case string:
		if intValue, err := strconv.Atoi(v); err == nil {
			return intValue, true
		}
		return 0, false
	default:
		return 0, false
	}
}
