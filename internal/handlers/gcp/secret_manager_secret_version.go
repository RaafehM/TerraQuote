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

// SecretManagerSecretVersionHandler handles cost estimation for GCP Secret Manager Secret Version.
// Secret versions have base storage costs and may have access costs (usage-based).
type SecretManagerSecretVersionHandler struct {
	*handlers.BaseHandler
}

// NewSecretManagerSecretVersionHandler creates a new Secret Manager Secret Version handler.
func NewSecretManagerSecretVersionHandler() *SecretManagerSecretVersionHandler {
	return &SecretManagerSecretVersionHandler{
		BaseHandler: handlers.NewBaseHandler(
			"google_secret_manager_secret_version",
			[]string{"region"},
		),
	}
}

// EstimateCost estimates the monthly cost for a Secret Manager Secret Version.
// Base cost for secret storage, with potential usage-based access costs.
func (h *SecretManagerSecretVersionHandler) EstimateCost(ctx context.Context, resourceConfig map[string]interface{}, lookupEngine lookup.Engine) (*handlers.Estimate, error) {
	// Extract region.
	region := h.extractRegion(resourceConfig)
	if region == "" {
		region = "us-central1" // Default region
	}

	// Build lookup request for Secret Manager pricing.
	// GCP Secret Manager pricing uses service="secretmanager" or "Secret Manager", SKU="Secret Version", Region=region.
	req := lookup.Request{
		Provider: pricing.ProviderGCP,
		Service:  "Secret Manager",
		SKU:      "Secret Version",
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
		// Secret Manager pricing not found - return unknown estimate.
		// Secret Manager has base storage costs and access costs (usage-based).
		return &handlers.Estimate{
			Cost:       0,
			Confidence: handlers.ConfidenceUnknown,
			Source:     lookup.SourceUnknown,
			Details:    fmt.Sprintf("Secret Manager pricing requires usage-based modeling. Region: %s. Provide a usage profile with --usage-profile or --usage-file to estimate access costs", region),
		}, nil
	}

	// Calculate monthly cost.
	monthlyCost := h.calculateMonthlyCost(result.Price.Amount, result.Price.Unit)

	confidence := handlers.ConfidenceExact
	if result.Source == lookup.SourceUnknown {
		confidence = handlers.ConfidenceEstimate
	}

	details := fmt.Sprintf("Secret Manager Secret Version - Region: %s. Note: Base storage cost included. Access costs are usage-based and require a usage profile", region)

	return &handlers.Estimate{
		Cost:       monthlyCost,
		Confidence: confidence,
		Source:     result.Source,
		Details:    details,
	}, nil
}

// extractRegion extracts the GCP region from the resource configuration.
func (h *SecretManagerSecretVersionHandler) extractRegion(resourceConfig map[string]interface{}) string {
	// Try region attribute first.
	if region, ok := getStringValue(resourceConfig, "region"); ok && region != "" {
		return normalizeRegion(region)
	}

	// Try location attribute.
	if location, ok := getStringValue(resourceConfig, "location"); ok && location != "" {
		return normalizeRegion(location)
	}

	// Try provider config.
	if provider, ok := resourceConfig["provider"].(map[string]interface{}); ok {
		if region, ok := getStringValue(provider, "region"); ok && region != "" {
			return normalizeRegion(region)
		}
		if location, ok := getStringValue(provider, "location"); ok && location != "" {
			return normalizeRegion(location)
		}
	}

	return ""
}

// calculateMonthlyCost calculates the monthly cost based on pricing unit.
func (h *SecretManagerSecretVersionHandler) calculateMonthlyCost(amount float64, unit string) float64 {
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

	// Default: assume monthly if unit is unclear
	return amount
}
