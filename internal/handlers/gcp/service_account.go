// Package gcp provides GCP resource handlers for cost estimation.
package gcp

import (
	"context"

	"github.com/raafeh/terraquote/internal/handlers"
	"github.com/raafeh/terraquote/internal/pricing/lookup"
)

// ServiceAccountHandler handles cost estimation for GCP ServiceAccount.
// ServiceAccounts are free resources - they incur no cost.
type ServiceAccountHandler struct {
	*handlers.BaseHandler
}

// NewServiceAccountHandler creates a new ServiceAccount handler.
func NewServiceAccountHandler() *ServiceAccountHandler {
	return &ServiceAccountHandler{
		BaseHandler: handlers.NewBaseHandler(
			"google_service_account",
			[]string{}, // No usage keys needed for free resources
		),
	}
}

// EstimateCost returns $0 with ConfidenceExact for ServiceAccount (free resource).
func (h *ServiceAccountHandler) EstimateCost(ctx context.Context, resourceConfig map[string]interface{}, lookupEngine *lookup.Engine) (*handlers.Estimate, error) {
	return &handlers.Estimate{
		Cost:       0,
		Confidence: handlers.ConfidenceExact,
		Source:     lookup.SourceBundled,
		Details:    "Free resource - no cost",
	}, nil
}
