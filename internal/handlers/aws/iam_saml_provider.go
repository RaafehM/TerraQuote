// Package aws provides AWS resource handlers for cost estimation.
package aws

import (
	"context"

	"github.com/raafeh/terraquote/internal/handlers"
	"github.com/raafeh/terraquote/internal/pricing/lookup"
)

// IAMSAMLProviderHandler handles cost estimation for AWS IAM SAML Provider.
// IAM SAML Providers are free resources - they incur no cost.
type IAMSAMLProviderHandler struct {
	*handlers.BaseHandler
}

// NewIAMSAMLProviderHandler creates a new IAM SAML Provider handler.
func NewIAMSAMLProviderHandler() *IAMSAMLProviderHandler {
	return &IAMSAMLProviderHandler{
		BaseHandler: handlers.NewBaseHandler(
			"aws_iam_saml_provider",
			[]string{}, // No usage keys needed for free resources
		),
	}
}

// EstimateCost returns $0 with ConfidenceExact for IAM SAML Provider (free resource).
func (h *IAMSAMLProviderHandler) EstimateCost(ctx context.Context, resourceConfig map[string]interface{}, lookupEngine *lookup.Engine) (*handlers.Estimate, error) {
	return &handlers.Estimate{
		Cost:       0,
		Confidence: handlers.ConfidenceExact,
		Source:     lookup.SourceBundled,
		Details:    "Free resource - no cost",
	}, nil
}
