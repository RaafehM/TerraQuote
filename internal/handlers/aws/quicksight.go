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

// QuickSightHandler handles cost estimation for AWS QuickSight account subscriptions.
// QuickSight has per-user and per-session pricing models.
type QuickSightHandler struct {
	*handlers.BaseHandler
}

// NewQuickSightHandler creates a new QuickSight handler.
func NewQuickSightHandler() *QuickSightHandler {
	return &QuickSightHandler{
		BaseHandler: handlers.NewBaseHandlerWithUsageCostKeys(
			"aws_quicksight_account_subscription",
			[]string{"region", "edition"},
			[]string{"users", "sessions"},
		),
	}
}

// EstimateCost estimates the monthly cost for an AWS QuickSight account subscription.
// It extracts subscription type (per-user vs per-session) and edition from the resource configuration.
func (h *QuickSightHandler) EstimateCost(ctx context.Context, resourceConfig map[string]interface{}, lookupEngine *lookup.Engine) (*handlers.Estimate, error) {
	// Extract region.
	region := h.extractRegion(resourceConfig)
	if region == "" {
		// Default to us-east-1 if region cannot be determined.
		region = "us-east-1"
	}

	// Extract edition (Standard, Enterprise, Enterprise + Q).
	edition := h.extractEdition(resourceConfig)
	if edition == "" {
		edition = "Standard" // Default to Standard
	}

	// Extract authentication type to determine pricing model.
	authType := h.extractAuthenticationType(resourceConfig)

	// Build lookup request for QuickSight pricing.
	req := lookup.Request{
		Provider: pricing.ProviderAWS,
		Service:  "quicksight",
		SKU:      fmt.Sprintf("%s-%s", edition, authType),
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
		// Provide a base estimate using standard QuickSight pricing.
		// Per-user pricing (Standard): $5/month per user
		// Per-user pricing (Enterprise): $18/month per user
		// Per-user pricing (Enterprise + Q): $24/month per user
		// Per-session pricing: $0.30-0.38 per session
		// Note: Actual cost depends on users or sessions from usage profile.
		baseCost := h.estimateBaseCost(edition, authType)

		return &handlers.Estimate{
			Cost:       baseCost,
			Confidence: handlers.ConfidenceEstimate,
			Source:     lookup.SourceUnknown,
			Details:    fmt.Sprintf("QuickSight - Edition: %s, Auth: %s, Region: %s. Provide a usage profile with users or sessions to estimate costs", edition, authType, region),
		}, nil
	}

	// QuickSight pricing depends on users or sessions, which we don't have from config.
	// Return an estimate indicating usage data is needed.
	return &handlers.Estimate{
		Cost:       0,
		Confidence: handlers.ConfidenceEstimate,
		Source:     result.Source,
		Details:    fmt.Sprintf("QuickSight - Edition: %s, Auth: %s, Region: %s. Provide a usage profile with users or sessions to estimate costs", edition, authType, region),
	}, nil
}

// extractEdition extracts the QuickSight edition from the resource configuration.
func (h *QuickSightHandler) extractEdition(resourceConfig map[string]interface{}) string {
	// Try "edition" attribute.
	if edition, ok := getStringValue(resourceConfig, "edition"); ok && edition != "" {
		return normalizeEdition(edition)
	}

	// Try "account_subscription" block.
	if subscription, ok := resourceConfig["account_subscription"].(map[string]interface{}); ok {
		if edition, ok := getStringValue(subscription, "edition"); ok && edition != "" {
			return normalizeEdition(edition)
		}
	}

	return "Standard" // Default
}

// extractAuthenticationType extracts the authentication type to determine pricing model.
func (h *QuickSightHandler) extractAuthenticationType(resourceConfig map[string]interface{}) string {
	// Try "authentication_method" attribute.
	if auth, ok := getStringValue(resourceConfig, "authentication_method"); ok && auth != "" {
		auth = strings.ToLower(auth)
		if auth == "iam" || auth == "iam_and_quicksight" {
			return "per-user"
		}
		if auth == "active_directory" || auth == "saml" {
			return "per-user"
		}
	}

	// Try "account_subscription" block.
	if subscription, ok := resourceConfig["account_subscription"].(map[string]interface{}); ok {
		if auth, ok := getStringValue(subscription, "authentication_method"); ok && auth != "" {
			auth = strings.ToLower(auth)
			if auth == "iam" || auth == "iam_and_quicksight" {
				return "per-user"
			}
		}
	}

	// Default to per-user pricing (most common).
	return "per-user"
}

// normalizeEdition normalizes QuickSight edition names.
func normalizeEdition(edition string) string {
	edition = strings.ToLower(strings.TrimSpace(edition))

	// Map variations to standard names.
	editionMap := map[string]string{
		"standard":          "Standard",
		"enterprise":        "Enterprise",
		"enterprise-q":      "Enterprise-Q",
		"enterprise + q":    "Enterprise-Q",
		"enterprise_plus_q": "Enterprise-Q",
	}

	if normalized, ok := editionMap[edition]; ok {
		return normalized
	}

	// Capitalize first letter if not found in map.
	if len(edition) > 0 {
		return strings.ToUpper(edition[:1]) + edition[1:]
	}

	return "Standard"
}

// estimateBaseCost estimates base cost for QuickSight based on edition and auth type.
func (h *QuickSightHandler) estimateBaseCost(edition, authType string) float64 {
	// Per-user pricing (monthly).
	if authType == "per-user" {
		switch edition {
		case "Standard":
			return 5.0 // $5/month per user
		case "Enterprise":
			return 18.0 // $18/month per user
		case "Enterprise-Q":
			return 24.0 // $24/month per user
		}
	}

	// Per-session pricing (per session).
	// This is typically $0.30-0.38 per session, but we return 0 since we need session count.
	return 0.0
}

// extractRegion extracts the AWS region from the resource configuration.
func (h *QuickSightHandler) extractRegion(resourceConfig map[string]interface{}) string {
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
