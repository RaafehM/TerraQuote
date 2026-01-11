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

// StorageHandler handles cost estimation for GCP Cloud Storage buckets.
// For MVP, this provides simplified storage cost estimation.
type StorageHandler struct {
	*handlers.BaseHandler
}

// NewStorageHandler creates a new GCP Cloud Storage handler.
func NewStorageHandler() *StorageHandler {
	return &StorageHandler{
		BaseHandler: handlers.NewBaseHandler(
			"google_storage_bucket",
			[]string{"location", "storage_class"},
		),
	}
}

// EstimateCost estimates the monthly cost for a GCP Cloud Storage bucket.
// For MVP, this provides a simplified estimate based on storage class and location.
// More detailed estimation (storage size, requests, data transfer) will be added in future phases.
func (h *StorageHandler) EstimateCost(ctx context.Context, resourceConfig map[string]interface{}, lookupEngine *lookup.Engine) (*handlers.Estimate, error) {
	// Extract location (region).
	location := h.extractLocation(resourceConfig)
	if location == "" {
		location = "us-central1" // Default region
	}

	// Extract storage class (optional, defaults to STANDARD).
	storageClass := h.extractStorageClass(resourceConfig)

	// For MVP, we estimate based on storage class and location.
	// Actual storage costs depend on usage (GB stored, requests, data transfer).
	// which requires usage-based modeling (Phase 1.4)

	// Build lookup request for GCP Storage pricing.
	// GCP Storage pricing uses service="storage", SKU=storageClass, Region=location.
	req := lookup.Request{
		Provider: pricing.ProviderGCP,
		Service:  "storage",
		SKU:      storageClass,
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
		// GCP Storage pricing not found - return unknown estimate.
		// In MVP, we can't estimate without usage data anyway.
		return &handlers.Estimate{
			Cost:       0,
			Confidence: handlers.ConfidenceUnknown,
			Source:     lookup.SourceUnknown,
			Details:    fmt.Sprintf("GCP Storage pricing requires usage-based modeling. Storage class: %s, Location: %s. Provide a usage profile with --usage-profile or --usage-file", storageClass, location),
		}, nil
	}

	// Return a placeholder estimate.
	// Actual cost calculation requires storage size and request volume via usage profile.
	details := fmt.Sprintf("GCP Cloud Storage bucket - Storage class: %s, Location: %s. Note: Actual costs depend on storage size and requests. Provide a usage profile with --usage-profile or --usage-file to estimate usage costs", storageClass, location)

	return &handlers.Estimate{
		Cost:       0, // Placeholder - requires usage data
		Confidence: handlers.ConfidenceUnknown,
		Source:     result.Source,
		Details:    details,
	}, nil
}

// extractLocation extracts the GCP location (region) from the resource configuration.
func (h *StorageHandler) extractLocation(resourceConfig map[string]interface{}) string {
	// Try location attribute first.
	if location, ok := getStringValue(resourceConfig, "location"); ok && location != "" {
		return normalizeRegion(location)
	}

	// Try provider config (nested structure).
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

// extractStorageClass extracts the GCP Storage storage class from the resource configuration.
// Defaults to "STANDARD" if not specified.
func (h *StorageHandler) extractStorageClass(resourceConfig map[string]interface{}) string {
	if storageClass, ok := getStringValue(resourceConfig, "storage_class"); ok && storageClass != "" {
		// Normalize to uppercase.
		return strings.ToUpper(storageClass)
	}

	// Check for lifecycle rules which might specify storage class transitions.
	if lifecycleRules, ok := resourceConfig["lifecycle_rule"].([]interface{}); ok {
		for _, rule := range lifecycleRules {
			if ruleMap, ok := rule.(map[string]interface{}); ok {
				if actions, ok := ruleMap["action"].([]interface{}); ok {
					for _, action := range actions {
						if actionMap, ok := action.(map[string]interface{}); ok {
							if storageClass, ok := getStringValue(actionMap, "storage_class"); ok && storageClass != "" {
								return strings.ToUpper(storageClass)
							}
						}
					}
				}
			}
		}
	}

	// Default to STANDARD storage class.
	return "STANDARD"
}
