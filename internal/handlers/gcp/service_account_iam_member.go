// Package gcp provides GCP resource handlers for cost estimation.
package gcp

import (
	"context"

	"github.com/raafeh/terraquote/internal/handlers"
	"github.com/raafeh/terraquote/internal/pricing/lookup"
)

// ServiceAccountIAMMemberHandler handles cost estimation for GCP ServiceAccountIAMMember.
// ServiceAccountIAMMembers are free resources - they incur no cost.
type ServiceAccountIAMMemberHandler struct {
	*handlers.BaseHandler
}

// NewServiceAccountIAMMemberHandler creates a new ServiceAccountIAMMember handler.
func NewServiceAccountIAMMemberHandler() *ServiceAccountIAMMemberHandler {
	return &ServiceAccountIAMMemberHandler{
		BaseHandler: handlers.NewBaseHandler(
			"google_service_account_iam_member",
			[]string{}, // No usage keys needed for free resources
		),
	}
}

// EstimateCost returns $0 with ConfidenceExact for ServiceAccountIAMMember (free resource).
func (h *ServiceAccountIAMMemberHandler) EstimateCost(ctx context.Context, resourceConfig map[string]interface{}, lookupEngine *lookup.Engine) (*handlers.Estimate, error) {
	return &handlers.Estimate{
		Cost:       0,
		Confidence: handlers.ConfidenceExact,
		Source:     lookup.SourceBundled,
		Details:    "Free resource - no cost",
	}, nil
}
