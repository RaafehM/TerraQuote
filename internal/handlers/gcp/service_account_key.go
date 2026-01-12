// Package gcp provides GCP resource handlers for cost estimation.
package gcp

import (
	"context"

	"github.com/raafeh/terraquote/internal/handlers"
	"github.com/raafeh/terraquote/internal/pricing/lookup"
)

// ServiceAccountKeyHandler handles cost estimation for GCP ServiceAccountKey.
// ServiceAccountKeys are free resources - they incur no cost.
type ServiceAccountKeyHandler struct {
	*handlers.BaseHandler
}

// NewServiceAccountKeyHandler creates a new ServiceAccountKey handler.
func NewServiceAccountKeyHandler() *ServiceAccountKeyHandler {
	return &ServiceAccountKeyHandler{
		BaseHandler: handlers.NewBaseHandler(
			"google_service_account_key",
			[]string{}, // No usage keys needed for free resources
		),
	}
}

// EstimateCost returns $0 with ConfidenceExact for ServiceAccountKey (free resource).
func (h *ServiceAccountKeyHandler) EstimateCost(ctx context.Context, resourceConfig map[string]interface{}, lookupEngine *lookup.Engine) (*handlers.Estimate, error) {
	return &handlers.Estimate{
		Cost:       0,
		Confidence: handlers.ConfidenceExact,
		Source:     lookup.SourceBundled,
		Details:    "Free resource - no cost",
	}, nil
}
