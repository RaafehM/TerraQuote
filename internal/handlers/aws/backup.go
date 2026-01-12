// Package aws provides AWS resource handlers for cost estimation.
package aws

import (
	"context"
	"fmt"

	"github.com/raafeh/terraquote/internal/handlers"
	"github.com/raafeh/terraquote/internal/pricing"
	"github.com/raafeh/terraquote/internal/pricing/lookup"
)

// BackupHandler handles cost estimation for AWS Backup vaults.
type BackupHandler struct {
	*handlers.BaseHandler
}

// NewBackupHandler creates a new Backup handler.
func NewBackupHandler() *BackupHandler {
	return &BackupHandler{
		BaseHandler: handlers.NewBaseHandlerWithUsageCostKeys(
			"aws_backup_vault",
			[]string{"region"},
			[]string{"storage_gb", "restore_requests"},
		),
	}
}

// EstimateCost estimates the monthly cost for an AWS Backup vault.
// It extracts the region from the resource configuration
// and looks up pricing from the lookup engine.
// Note: Actual storage costs depend on storage_gb from usage profile.
// Restore costs are usage-based and require restore_requests.
func (h *BackupHandler) EstimateCost(ctx context.Context, resourceConfig map[string]interface{}, lookupEngine *lookup.Engine) (*handlers.Estimate, error) {
	// Extract region.
	region := h.extractRegion(resourceConfig)
	if region == "" {
		// Default to us-east-1 if region cannot be determined.
		region = "us-east-1"
	}

	// Build lookup request for Backup storage pricing.
	req := lookup.Request{
		Provider: pricing.ProviderAWS,
		Service:  "backup",
		SKU:      "storage",
		Region:   region,
	}

	// Look up storage pricing.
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
			Details:    fmt.Sprintf("Backup storage pricing not found in region %s. Provide a usage profile with storage_gb to estimate storage costs", region),
		}, nil
	}

	// Note: Actual storage cost requires storage_gb from usage profile.
	// Restore costs are usage-based and require restore_requests.
	details := fmt.Sprintf("Backup Vault - Region: %s. Note: Storage costs depend on storage_gb. Restore costs are usage-based and require restore_requests. Provide a usage profile with --usage-profile or --usage-file to estimate costs", region)

	return &handlers.Estimate{
		Cost:       0, // Placeholder - requires usage data
		Confidence: handlers.ConfidenceEstimate,
		Source:     result.Source,
		Details:    details,
	}, nil
}

// extractRegion extracts the AWS region from the resource configuration.
func (h *BackupHandler) extractRegion(resourceConfig map[string]interface{}) string {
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
