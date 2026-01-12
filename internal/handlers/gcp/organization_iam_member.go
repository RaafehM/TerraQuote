// Package gcp provides GCP resource handlers for cost estimation.
package gcp

import (
	"context"

	"github.com/raafeh/terraquote/internal/handlers"
	"github.com/raafeh/terraquote/internal/pricing/lookup"
)

// OrganizationIAMMemberHandler handles cost estimation for GCP OrganizationIAMMember.
// OrganizationIAMMembers are free resources - they incur no cost.
type OrganizationIAMMemberHandler struct {
	*handlers.BaseHandler
}

// NewOrganizationIAMMemberHandler creates a new OrganizationIAMMember handler.
func NewOrganizationIAMMemberHandler() *OrganizationIAMMemberHandler {
	return &OrganizationIAMMemberHandler{
		BaseHandler: handlers.NewBaseHandler(
			"google_organization_iam_member",
			[]string{}, // No usage keys needed for free resources
		),
	}
}

// EstimateCost returns $0 with ConfidenceExact for OrganizationIAMMember (free resource).
func (h *OrganizationIAMMemberHandler) EstimateCost(ctx context.Context, resourceConfig map[string]interface{}, lookupEngine *lookup.Engine) (*handlers.Estimate, error) {
	return &handlers.Estimate{
		Cost:       0,
		Confidence: handlers.ConfidenceExact,
		Source:     lookup.SourceBundled,
		Details:    "Free resource - no cost",
	}, nil
}
