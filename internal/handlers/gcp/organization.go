// Package gcp provides GCP resource handlers for cost estimation.
package gcp

import (
	"context"

	"github.com/raafeh/terraquote/internal/handlers"
	"github.com/raafeh/terraquote/internal/pricing/lookup"
)

// OrganizationHandler handles cost estimation for GCP Organization.
// Organizations are free resources - they incur no cost.
type OrganizationHandler struct {
	*handlers.BaseHandler
}

// NewOrganizationHandler creates a new Organization handler.
func NewOrganizationHandler() *OrganizationHandler {
	return &OrganizationHandler{
		BaseHandler: handlers.NewBaseHandler(
			"google_organization",
			[]string{}, // No usage keys needed for free resources
		),
	}
}

// EstimateCost returns $0 with ConfidenceExact for Organization (free resource).
func (h *OrganizationHandler) EstimateCost(ctx context.Context, resourceConfig map[string]interface{}, lookupEngine *lookup.Engine) (*handlers.Estimate, error) {
	return &handlers.Estimate{
		Cost:       0,
		Confidence: handlers.ConfidenceExact,
		Source:     lookup.SourceBundled,
		Details:    "Free resource - no cost",
	}, nil
}
