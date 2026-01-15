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

// StorageObjectHandler handles cost estimation for GCP Cloud Storage bucket objects.
// Storage objects inherit bucket location and storage class.
// Operations are usage-based.
type StorageObjectHandler struct {
	*handlers.BaseHandler
}

// NewStorageObjectHandler creates a new GCP Cloud Storage object handler.
func NewStorageObjectHandler() *StorageObjectHandler {
	return &StorageObjectHandler{
		BaseHandler: handlers.NewBaseHandler(
			"google_storage_bucket_object",
			[]string{"bucket", "location"},
		),
	}
}

// EstimateCost estimates the monthly cost for a GCP Cloud Storage bucket object.
// Storage objects inherit bucket location and storage class.
// Operations are usage-based.
func (h *StorageObjectHandler) EstimateCost(ctx context.Context, resourceConfig map[string]interface{}, lookupEngine *lookup.Engine) (*handlers.Estimate, error) {
	// Extract bucket reference to get location and storage class.
	bucket, ok := getStringValue(resourceConfig, "bucket")
	if !ok || bucket == "" {
		return &handlers.Estimate{
			Cost:       0,
			Confidence: handlers.ConfidenceUnknown,
			Source:     lookup.SourceUnknown,
			Details:    "missing required attribute: bucket",
		}, nil
	}

	// Extract location (from bucket or directly).
	location := h.extractLocation(resourceConfig)
	if location == "" {
		location = "us-central1" // Default region
	}

	// Extract storage class (from bucket or directly).
	storageClass := h.extractStorageClass(resourceConfig)

	// Build lookup request for GCP Storage pricing.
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
		return &handlers.Estimate{
			Cost:       0,
			Confidence: handlers.ConfidenceUnknown,
			Source:     lookup.SourceUnknown,
			Details:    fmt.Sprintf("GCP Storage pricing requires usage-based modeling. Storage class: %s, Location: %s. Provide a usage profile with --usage-profile or --usage-file", storageClass, location),
		}, nil
	}

	// Return a placeholder estimate noting that actual costs depend on usage.
	details := fmt.Sprintf("GCP Cloud Storage object - Bucket: %s, Storage class: %s, Location: %s. Note: Actual costs depend on storage size and operations. Provide a usage profile with --usage-profile or --usage-file to estimate usage costs", bucket, storageClass, location)

	return &handlers.Estimate{
		Cost:       0, // Placeholder - requires usage data
		Confidence: handlers.ConfidenceUnknown,
		Source:     result.Source,
		Details:    details,
	}, nil
}

// UsageCostKeys returns the list of usage cost keys that this resource supports.
func (h *StorageObjectHandler) UsageCostKeys() []string {
	return []string{"storage_gb", "operations"}
}

// extractLocation extracts the GCP location (region) from the resource configuration.
func (h *StorageObjectHandler) extractLocation(resourceConfig map[string]interface{}) string {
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
func (h *StorageObjectHandler) extractStorageClass(resourceConfig map[string]interface{}) string {
	if storageClass, ok := getStringValue(resourceConfig, "storage_class"); ok && storageClass != "" {
		return normalizeStorageClass(storageClass)
	}

	// Default to STANDARD storage class.
	return "STANDARD"
}

// normalizeStorageClass normalizes storage class names to uppercase.
func normalizeStorageClass(storageClass string) string {
	storageClass = strings.ToUpper(strings.TrimSpace(storageClass))
	return storageClass
}
