// Package aws provides AWS resource handlers for cost estimation.
package aws

import (
	"context"
	"fmt"

	"github.com/raafeh/terraquote/internal/handlers"
	"github.com/raafeh/terraquote/internal/pricing"
	"github.com/raafeh/terraquote/internal/pricing/lookup"
)

// SecretsManagerHandler handles cost estimation for AWS Secrets Manager secrets.
type SecretsManagerHandler struct {
	*handlers.BaseHandler
}

// NewSecretsManagerHandler creates a new Secrets Manager handler.
func NewSecretsManagerHandler() *SecretsManagerHandler {
	return &SecretsManagerHandler{
		BaseHandler: handlers.NewBaseHandlerWithUsageCostKeys(
			"aws_secretsmanager_secret",
			[]string{"region"},
			[]string{"api_calls"},
		),
	}
}

// EstimateCost estimates the monthly cost for an AWS Secrets Manager secret.
// Secrets Manager charges $0.40 per secret per month + API call costs.
func (h *SecretsManagerHandler) EstimateCost(ctx context.Context, resourceConfig map[string]interface{}, lookupEngine *lookup.Engine) (*handlers.Estimate, error) {
	// Extract region.
	region := h.extractRegion(resourceConfig)
	if region == "" {
		region = "us-east-1"
	}

	// Build lookup request.
	req := lookup.Request{
		Provider: pricing.ProviderAWS,
		Service:  "secretsmanager",
		SKU:      "secret",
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

	var monthlyCost float64
	var confidence handlers.Confidence = handlers.ConfidenceExact
	var details string

	if result.Found {
		monthlyCost = result.Price.Amount
		confidence = handlers.ConfidenceExact
		if result.Source == lookup.SourceUnknown {
			confidence = handlers.ConfidenceUnknown
		}
		details = fmt.Sprintf("Secrets Manager Secret - Region: %s ($0.40 per secret/month + API call costs)", region)
	} else {
		// Default pricing: $0.40 per secret per month.
		monthlyCost = 0.40
		confidence = handlers.ConfidenceEstimate
		details = fmt.Sprintf("Secrets Manager Secret - Region: %s (estimated $0.40 per secret/month + API call costs)", region)
	}

	return &handlers.Estimate{
		Cost:       monthlyCost,
		Confidence: confidence,
		Source:     result.Source,
		Details:    details,
	}, nil
}

// extractRegion extracts the AWS region from the resource configuration.
func (h *SecretsManagerHandler) extractRegion(resourceConfig map[string]interface{}) string {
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
