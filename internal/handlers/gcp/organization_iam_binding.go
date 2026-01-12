// Package gcp provides GCP resource handlers for cost estimation.
package gcp

import (
	"context"

	"github.com/raafeh/terraquote/internal/handlers"
	"github.com/raafeh/terraquote/internal/pricing/lookup"
)

// OrganizationIAMBindingHandler handles cost estimation for GCP OrganizationIAMBinding.
// OrganizationIAMBindings are free resources - they incur no cost.
type OrganizationIAMBindingHandler struct {
	*handlers.BaseHandler
}

// NewOrganizationIAMBindingHandler creates a new OrganizationIAMBinding handler.
func NewOrganizationIAMBindingHandler() *OrganizationIAMBindingHandler {
	return &OrganizationIAMBindingHandler{
		BaseHandler: handlers.NewBaseHandler(
			"google_organization_iam_binding",
			[]string{}, // No usage keys needed for free resources
		),
	}
}

// EstimateCost returns $0 with ConfidenceExact for OrganizationIAMBinding (free resource).
func (h *OrganizationIAMBindingHandler) EstimateCost(ctx context.Context, resourceConfig map[string]interface{}, lookupEngine *lookup.Engine) (*handlers.Estimate, error) {
	return &handlers.Estimate{
		Cost:       0,
		Confidence: handlers.ConfidenceExact,
		Source:     lookup.SourceBundled,
		Details:    "Free resource - no cost",
	}, nil
}
