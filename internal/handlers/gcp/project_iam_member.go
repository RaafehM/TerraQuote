// Package gcp provides GCP resource handlers for cost estimation.
package gcp

import (
	"context"

	"github.com/raafeh/terraquote/internal/handlers"
	"github.com/raafeh/terraquote/internal/pricing/lookup"
)

// ProjectIAMMemberHandler handles cost estimation for GCP ProjectIAMMember.
// ProjectIAMMembers are free resources - they incur no cost.
type ProjectIAMMemberHandler struct {
	*handlers.BaseHandler
}

// NewProjectIAMMemberHandler creates a new ProjectIAMMember handler.
func NewProjectIAMMemberHandler() *ProjectIAMMemberHandler {
	return &ProjectIAMMemberHandler{
		BaseHandler: handlers.NewBaseHandler(
			"google_project_iam_member",
			[]string{}, // No usage keys needed for free resources
		),
	}
}

// EstimateCost returns $0 with ConfidenceExact for ProjectIAMMember (free resource).
func (h *ProjectIAMMemberHandler) EstimateCost(ctx context.Context, resourceConfig map[string]interface{}, lookupEngine *lookup.Engine) (*handlers.Estimate, error) {
	return &handlers.Estimate{
		Cost:       0,
		Confidence: handlers.ConfidenceExact,
		Source:     lookup.SourceBundled,
		Details:    "Free resource - no cost",
	}, nil
}
