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

// ECRHandler handles cost estimation for AWS ECR (Elastic Container Registry) repositories.
// ECR charges for storage (GB-month) and data transfer (usage-based).
type ECRHandler struct {
	*handlers.BaseHandler
}

// NewECRHandler creates a new ECR repository handler.
func NewECRHandler() *ECRHandler {
	return &ECRHandler{
		BaseHandler: handlers.NewBaseHandlerWithUsageCostKeys(
			"aws_ecr_repository",
			[]string{"region"},
			[]string{"storage_gb", "data_transfer_gb"},
		),
	}
}

// EstimateCost estimates the monthly cost for an AWS ECR repository.
// It extracts region and estimates storage costs. Data transfer costs are usage-based.
func (h *ECRHandler) EstimateCost(ctx context.Context, resourceConfig map[string]interface{}, lookupEngine *lookup.Engine) (*handlers.Estimate, error) {
	// Extract region.
	region := h.extractRegion(resourceConfig)
	if region == "" {
		// Default to us-east-1 if region cannot be determined.
		region = "us-east-1"
	}

	// Extract image scanning configuration (affects costs but minimal).
	imageScanningEnabled := h.extractImageScanningEnabled(resourceConfig)

	// Build lookup request for ECR storage pricing.
	req := lookup.Request{
		Provider: pricing.ProviderAWS,
		Service:  "ecr",
		SKU:      "storage",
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
		// Provide a base estimate using standard ECR pricing.
		// ECR: $0.10 per GB-month for storage
		// First 500 MB/month is free
		return &handlers.Estimate{
			Cost:       0,
			Confidence: handlers.ConfidenceEstimate,
			Source:     lookup.SourceUnknown,
			Details:    fmt.Sprintf("ECR Repository - Region: %s. Provide a usage profile with storage_gb to estimate costs. First 500 MB/month is free, then $0.10 per GB-month", region),
		}, nil
	}

	// ECR pricing is per GB-month, but we don't have storage size from config.
	// Return an estimate indicating usage data is needed.
	// First 500 MB/month is free, then $0.10 per GB-month.
	details := fmt.Sprintf("ECR Repository - Region: %s", region)
	if imageScanningEnabled {
		details += ", Image scanning enabled"
	}
	details += fmt.Sprintf(". Provide a usage profile with storage_gb to estimate costs. First 500 MB/month is free, then $%.5f per GB-month", result.Price.Amount)

	return &handlers.Estimate{
		Cost:       0,
		Confidence: handlers.ConfidenceEstimate,
		Source:     result.Source,
		Details:    details,
	}, nil
}

// extractImageScanningEnabled extracts whether image scanning is enabled.
func (h *ECRHandler) extractImageScanningEnabled(resourceConfig map[string]interface{}) bool {
	// Try image_scanning_configuration block.
	if imageScanning, ok := resourceConfig["image_scanning_configuration"].(map[string]interface{}); ok {
		if scanOnPush, ok := imageScanning["scan_on_push"].(bool); ok {
			return scanOnPush
		}
		if scanOnPush, ok := getStringValue(imageScanning, "scan_on_push"); ok {
			return strings.ToLower(scanOnPush) == "true"
		}
	}

	// Try direct attribute.
	if scanOnPush, ok := resourceConfig["scan_on_push"].(bool); ok {
		return scanOnPush
	}
	if scanOnPush, ok := getStringValue(resourceConfig, "scan_on_push"); ok {
		return strings.ToLower(scanOnPush) == "true"
	}

	return false
}

// extractRegion extracts the AWS region from the resource configuration.
func (h *ECRHandler) extractRegion(resourceConfig map[string]interface{}) string {
	// Try region attribute first.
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
