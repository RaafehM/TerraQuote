// Package gcp provides GCP resource handlers for cost estimation.
package gcp

import (
	"context"

	"github.com/raafeh/terraquote/internal/handlers"
	"github.com/raafeh/terraquote/internal/pricing/lookup"
)

// ServiceAccountIAMBindingHandler handles cost estimation for GCP ServiceAccountIAMBinding.
// ServiceAccountIAMBindings are free resources - they incur no cost.
type ServiceAccountIAMBindingHandler struct {
	*handlers.BaseHandler
}

// NewServiceAccountIAMBindingHandler creates a new ServiceAccountIAMBinding handler.
func NewServiceAccountIAMBindingHandler() *ServiceAccountIAMBindingHandler {
	return &ServiceAccountIAMBindingHandler{
		BaseHandler: handlers.NewBaseHandler(
			"google_service_account_iam_binding",
			[]string{}, // No usage keys needed for free resources
		),
	}
}

// EstimateCost returns $0 with ConfidenceExact for ServiceAccountIAMBinding (free resource).
func (h *ServiceAccountIAMBindingHandler) EstimateCost(ctx context.Context, resourceConfig map[string]interface{}, lookupEngine *lookup.Engine) (*handlers.Estimate, error) {
	return &handlers.Estimate{
		Cost:       0,
		Confidence: handlers.ConfidenceExact,
		Source:     lookup.SourceBundled,
		Details:    "Free resource - no cost",
	}, nil
}
