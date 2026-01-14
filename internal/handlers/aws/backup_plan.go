// Package aws provides AWS resource handlers for cost estimation.
package aws

import (
	"context"
	"fmt"

	"github.com/raafeh/terraquote/internal/handlers"
	"github.com/raafeh/terraquote/internal/pricing"
	"github.com/raafeh/terraquote/internal/pricing/lookup"
)

// BackupPlanHandler handles cost estimation for AWS Backup plans.
type BackupPlanHandler struct {
	*handlers.BaseHandler
}

// NewBackupPlanHandler creates a new Backup Plan handler.
func NewBackupPlanHandler() *BackupPlanHandler {
	return &BackupPlanHandler{
		BaseHandler: handlers.NewBaseHandlerWithUsageCostKeys(
			"aws_backup_plan",
			[]string{"region"},
			[]string{"storage_gb", "restore_requests"},
		),
	}
}

// EstimateCost estimates the monthly cost for an AWS Backup plan.
// Backup plan costs depend on backup frequency, retention, storage, and restore operations.
func (h *BackupPlanHandler) EstimateCost(ctx context.Context, resourceConfig map[string]interface{}, lookupEngine *lookup.Engine) (*handlers.Estimate, error) {
	// Extract region.
	region := h.extractRegion(resourceConfig)
	if region == "" {
		region = "us-east-1"
	}

	// Extract backup rules to determine frequency and retention.
	backupRules := h.extractBackupRules(resourceConfig)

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

	// Build details string.
	details := fmt.Sprintf("Backup Plan - Region: %s", region)
	if len(backupRules) > 0 {
		details += fmt.Sprintf(", Rules: %d", len(backupRules))
	}
	details += ". Provide a usage profile with --usage-profile or --usage-file to estimate storage and restore costs"

	if !result.Found {
		return &handlers.Estimate{
			Cost:       0,
			Confidence: handlers.ConfidenceUnknown,
			Source:     lookup.SourceUnknown,
			Details:    details,
		}, nil
	}

	// Return placeholder estimate (requires usage data).
	return &handlers.Estimate{
		Cost:       0, // Placeholder - requires usage data
		Confidence: handlers.ConfidenceEstimate,
		Source:     result.Source,
		Details:    details,
	}, nil
}

// extractBackupRules extracts backup rules from the resource configuration.
func (h *BackupPlanHandler) extractBackupRules(resourceConfig map[string]interface{}) []map[string]interface{} {
	var rules []map[string]interface{}

	// Try rule blocks.
	if ruleBlocks, ok := resourceConfig["rule"].([]interface{}); ok {
		for _, rule := range ruleBlocks {
			if ruleMap, ok := rule.(map[string]interface{}); ok {
				rules = append(rules, ruleMap)
			}
		}
	}

	return rules
}

// extractRegion extracts the AWS region from the resource configuration.
func (h *BackupPlanHandler) extractRegion(resourceConfig map[string]interface{}) string {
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
