// Package aws provides AWS resource handlers for cost estimation.
package aws

import (
	"context"

	"github.com/raafeh/terraquote/internal/handlers"
	"github.com/raafeh/terraquote/internal/pricing/lookup"
)

// IAMOpenIDConnectProviderHandler handles cost estimation for AWS IAM OpenID Connect Provider.
// IAM OpenID Connect Providers are free resources - they incur no cost.
type IAMOpenIDConnectProviderHandler struct {
	*handlers.BaseHandler
}

// NewIAMOpenIDConnectProviderHandler creates a new IAM OpenID Connect Provider handler.
func NewIAMOpenIDConnectProviderHandler() *IAMOpenIDConnectProviderHandler {
	return &IAMOpenIDConnectProviderHandler{
		BaseHandler: handlers.NewBaseHandler(
			"aws_iam_openid_connect_provider",
			[]string{}, // No usage keys needed for free resources
		),
	}
}

// EstimateCost returns $0 with ConfidenceExact for IAM OpenID Connect Provider (free resource).
func (h *IAMOpenIDConnectProviderHandler) EstimateCost(ctx context.Context, resourceConfig map[string]interface{}, lookupEngine *lookup.Engine) (*handlers.Estimate, error) {
	return &handlers.Estimate{
		Cost:       0,
		Confidence: handlers.ConfidenceExact,
		Source:     lookup.SourceBundled,
		Details:    "Free resource - no cost",
	}, nil
}
