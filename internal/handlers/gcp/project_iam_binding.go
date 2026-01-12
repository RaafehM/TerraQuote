// Package gcp provides GCP resource handlers for cost estimation.
package gcp

import (
	"context"

	"github.com/raafeh/terraquote/internal/handlers"
	"github.com/raafeh/terraquote/internal/pricing/lookup"
)

// ProjectIAMBindingHandler handles cost estimation for GCP ProjectIAMBinding.
// ProjectIAMBindings are free resources - they incur no cost.
type ProjectIAMBindingHandler struct {
	*handlers.BaseHandler
}

// NewProjectIAMBindingHandler creates a new ProjectIAMBinding handler.
func NewProjectIAMBindingHandler() *ProjectIAMBindingHandler {
	return &ProjectIAMBindingHandler{
		BaseHandler: handlers.NewBaseHandler(
			"google_project_iam_binding",
			[]string{}, // No usage keys needed for free resources
		),
	}
}

// EstimateCost returns $0 with ConfidenceExact for ProjectIAMBinding (free resource).
func (h *ProjectIAMBindingHandler) EstimateCost(ctx context.Context, resourceConfig map[string]interface{}, lookupEngine *lookup.Engine) (*handlers.Estimate, error) {
	return &handlers.Estimate{
		Cost:       0,
		Confidence: handlers.ConfidenceExact,
		Source:     lookup.SourceBundled,
		Details:    "Free resource - no cost",
	}, nil
}
