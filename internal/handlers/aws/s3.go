// Package aws provides AWS resource handlers for cost estimation.
package aws

import (
	"context"
	"fmt"

	"github.com/raafeh/terraquote/internal/handlers"
	"github.com/raafeh/terraquote/internal/pricing"
	"github.com/raafeh/terraquote/internal/pricing/lookup"
)

// S3Handler handles cost estimation for AWS S3 buckets.
// For MVP, this provides simplified storage cost estimation.
type S3Handler struct {
	*handlers.BaseHandler
}

// NewS3Handler creates a new S3 handler.
func NewS3Handler() *S3Handler {
	return &S3Handler{
		BaseHandler: handlers.NewBaseHandlerWithUsageCostKeys(
			"aws_s3_bucket",
			[]string{"region"},
			[]string{"storage_gb", "put_requests", "get_requests", "data_transfer_gb"},
		),
	}
}

// EstimateCost estimates the monthly cost for an AWS S3 bucket.
// For MVP, this provides a simplified estimate based on storage class and region.
// More detailed estimation (storage size, requests, data transfer) will be added in future phases.
func (h *S3Handler) EstimateCost(ctx context.Context, resourceConfig map[string]interface{}, lookupEngine *lookup.Engine) (*handlers.Estimate, error) {
	// Extract region.
	region := h.extractRegion(resourceConfig)
	if region == "" {
		region = "us-east-1" // Default region
	}

	// Extract storage class (optional, defaults to STANDARD).
	storageClass := h.extractStorageClass(resourceConfig)

	// For MVP, we estimate based on storage class and region.
	// Actual storage costs depend on usage (GB stored, requests, data transfer).
	// which requires usage-based modeling (Phase 1.4)

	// Build lookup request for S3 storage pricing.
	// AWS S3 pricing uses service="s3", SKU=storageClass, Region=region.
	req := lookup.Request{
		Provider: pricing.ProviderAWS,
		Service:  "s3",
		SKU:      storageClass,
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
		// S3 pricing not found - return unknown estimate.
		// In MVP, we can't estimate without usage data anyway.
		return &handlers.Estimate{
			Cost:       0,
			Confidence: handlers.ConfidenceUnknown,
			Source:     lookup.SourceUnknown,
			Details:    fmt.Sprintf("S3 storage pricing requires usage-based modeling. Storage class: %s, Region: %s. Provide a usage profile with --usage-profile or --usage-file", storageClass, region),
		}, nil
	}

	// Return a placeholder estimate.
	// Actual cost calculation requires storage size and request volume via usage profile.
	details := fmt.Sprintf("S3 bucket - Storage class: %s, Region: %s. Note: Actual costs depend on storage size and requests. Provide a usage profile with --usage-profile or --usage-file to estimate usage costs", storageClass, region)

	return &handlers.Estimate{
		Cost:       0, // Placeholder - requires usage data
		Confidence: handlers.ConfidenceUnknown,
		Source:     result.Source,
		Details:    details,
	}, nil
}

// extractRegion extracts the AWS region from the resource configuration.
func (h *S3Handler) extractRegion(resourceConfig map[string]interface{}) string {
	// Try region attribute.
	if region, ok := getStringValue(resourceConfig, "region"); ok && region != "" {
		return normalizeRegion(region)
	}

	// Try provider config.
	if provider, ok := resourceConfig["provider"].(map[string]interface{}); ok {
		if region, ok := getStringValue(provider, "region"); ok && region != "" {
			return normalizeRegion(region)
		}
	}

	return ""
}

// extractStorageClass extracts the S3 storage class from the resource configuration.
// Defaults to "STANDARD" if not specified.
func (h *S3Handler) extractStorageClass(resourceConfig map[string]interface{}) string {
	// Check for versioning configuration which might indicate storage class.
	if versioning, ok := resourceConfig["versioning"].(map[string]interface{}); ok {
		if _, enabled := versioning["enabled"].(bool); enabled {
			// Versioning enabled might affect storage costs.
			// For MVP, we don't adjust pricing based on versioning.
			_ = enabled // Placeholder for future versioning-based pricing logic
		}
	}

	// Check for lifecycle rules which might specify storage class transitions.
	if lifecycleRules, ok := resourceConfig["lifecycle_rule"].([]interface{}); ok {
		for _, rule := range lifecycleRules {
			if ruleMap, ok := rule.(map[string]interface{}); ok {
				if transitions, ok := ruleMap["transition"].([]interface{}); ok {
					for _, transition := range transitions {
						if transMap, ok := transition.(map[string]interface{}); ok {
							if storageClass, ok := getStringValue(transMap, "storage_class"); ok && storageClass != "" {
								return storageClass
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
