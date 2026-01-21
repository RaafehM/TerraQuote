// Package gcp provides GCP resource handlers for cost estimation.
package gcp

import (
	"context"

	"github.com/raafeh/terraquote/internal/handlers"
	"github.com/raafeh/terraquote/internal/pricing/lookup"
)

// SecretManagerSecretIAMBindingHandler handles cost estimation for GCP SecretManagerSecretIAMBinding.
// SecretManagerSecretIAMBindings are free resources - they incur no cost.
type SecretManagerSecretIAMBindingHandler struct {
	*handlers.BaseHandler
}

// NewSecretManagerSecretIAMBindingHandler creates a new SecretManagerSecretIAMBinding handler.
func NewSecretManagerSecretIAMBindingHandler() *SecretManagerSecretIAMBindingHandler {
	return &SecretManagerSecretIAMBindingHandler{
		BaseHandler: handlers.NewBaseHandler(
			"google_secret_manager_secret_iam_binding",
			[]string{}, // No usage keys needed for free resources
		),
	}
}

// EstimateCost returns $0 with ConfidenceExact for SecretManagerSecretIAMBinding (free resource).
func (h *SecretManagerSecretIAMBindingHandler) EstimateCost(ctx context.Context, resourceConfig map[string]interface{}, lookupEngine lookup.Engine) (*handlers.Estimate, error) {
	return &handlers.Estimate{
		Cost:       0,
		Confidence: handlers.ConfidenceExact,
		Source:     lookup.SourceBundled,
		Details:    "Free resource - no cost",
	}, nil
}
