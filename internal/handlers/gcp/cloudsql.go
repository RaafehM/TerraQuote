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

// CloudSQLHandler handles cost estimation for Google Cloud SQL instances.
type CloudSQLHandler struct {
	*handlers.BaseHandler
}

// NewCloudSQLHandler creates a new Cloud SQL handler.
func NewCloudSQLHandler() *CloudSQLHandler {
	return &CloudSQLHandler{
		BaseHandler: handlers.NewBaseHandler(
			"google_sql_database_instance",
			[]string{"database_version", "settings", "region"},
		),
	}
}

// EstimateCost estimates the monthly cost for a Cloud SQL instance.
// The cost is determined by the instance tier (machine type) and database version.
func (h *CloudSQLHandler) EstimateCost(ctx context.Context, resourceConfig map[string]interface{}, lookupEngine *lookup.Engine) (*handlers.Estimate, error) {
	// Extract region.
	region := h.extractRegion(resourceConfig)
	if region == "" {
		region = "us-central1" // Default region
	}

	// Extract database version.
	databaseVersion := h.extractDatabaseVersion(resourceConfig)

	// Extract instance tier (machine type).
	tier := h.extractTier(resourceConfig)
	if tier == "" {
		return &handlers.Estimate{
			Cost:       0,
			Confidence: handlers.ConfidenceUnknown,
			Source:     lookup.SourceUnknown,
			Details:    "missing required tier configuration in settings",
		}, nil
	}

	// Build SKU for lookup: {tier} or {databaseVersion}-{tier}
	sku := tier
	if databaseVersion != "" {
		sku = fmt.Sprintf("%s-%s", databaseVersion, tier)
	}

	// Build lookup request.
	req := lookup.Request{
		Provider: pricing.ProviderGCP,
		Service:  "sql",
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
			Details:    fmt.Sprintf("pricing not found for Cloud SQL tier %s (database version: %s) in region %s", tier, databaseVersion, region),
		}, nil
	}

	// Calculate monthly cost.
	monthlyCost := h.calculateMonthlyCost(result.Price.Amount, result.Price.Unit)

	confidence := handlers.ConfidenceExact
	if result.Source == lookup.SourceUnknown {
		confidence = handlers.ConfidenceEstimate
	}

	details := fmt.Sprintf("Cloud SQL Instance - Tier: %s, Database: %s, Region: %s", tier, databaseVersion, region)
	if databaseVersion == "" {
		details = fmt.Sprintf("Cloud SQL Instance - Tier: %s, Region: %s", tier, region)
	}

	return &handlers.Estimate{
		Cost:       monthlyCost,
		Confidence: confidence,
		Source:     result.Source,
		Details:    details,
	}, nil
}

// extractTier extracts the instance tier (machine type) from the settings.
func (h *CloudSQLHandler) extractTier(resourceConfig map[string]interface{}) string {
	// Try settings.tier first (most common).
	if settings, ok := resourceConfig["settings"].(map[string]interface{}); ok {
		if tier, ok := getStringValue(settings, "tier"); ok && tier != "" {
			return tier
		}
	}

	// Try settings.machine_type (alternative).
	if settings, ok := resourceConfig["settings"].(map[string]interface{}); ok {
		if machineType, ok := getStringValue(settings, "machine_type"); ok && machineType != "" {
			return machineType
		}
	}

	return ""
}

// extractDatabaseVersion extracts the database version from the configuration.
func (h *CloudSQLHandler) extractDatabaseVersion(resourceConfig map[string]interface{}) string {
	// Try database_version attribute.
	if version, ok := getStringValue(resourceConfig, "database_version"); ok && version != "" {
		// Normalize common database versions.
		version = strings.ToLower(version)
		if strings.Contains(version, "mysql") {
			return "MYSQL"
		}
		if strings.Contains(version, "postgres") {
			return "POSTGRES"
		}
		if strings.Contains(version, "sqlserver") {
			return "SQLSERVER"
		}
		return strings.ToUpper(version)
	}

	return ""
}

// extractRegion extracts the GCP region from the resource configuration.
func (h *CloudSQLHandler) extractRegion(resourceConfig map[string]interface{}) string {
	// Try region attribute first.
	if region, ok := getStringValue(resourceConfig, "region"); ok && region != "" {
		return normalizeRegion(region)
	}

	// Try settings.availability_type to infer region (if available).
	// For MVP, we'll skip this complex resolution.

	// Try provider config.
	if provider, ok := resourceConfig["provider"].(map[string]interface{}); ok {
		if region, ok := getStringValue(provider, "region"); ok && region != "" {
			return normalizeRegion(region)
		}
	}

	return ""
}

// calculateMonthlyCost calculates the monthly cost based on hourly pricing.
func (h *CloudSQLHandler) calculateMonthlyCost(amount float64, unit string) float64 {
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
