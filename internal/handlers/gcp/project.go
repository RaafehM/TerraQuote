// Package gcp provides GCP resource handlers for cost estimation.
package gcp

import (
	"context"

	"github.com/raafeh/terraquote/internal/handlers"
	"github.com/raafeh/terraquote/internal/pricing/lookup"
)

// ProjectHandler handles cost estimation for GCP Project.
// Projects are free resources - they incur no cost.
type ProjectHandler struct {
	*handlers.BaseHandler
}

// NewProjectHandler creates a new Project handler.
func NewProjectHandler() *ProjectHandler {
	return &ProjectHandler{
		BaseHandler: handlers.NewBaseHandler(
			"google_project",
			[]string{}, // No usage keys needed for free resources
		),
	}
}

// EstimateCost returns $0 with ConfidenceExact for Project (free resource).
func (h *ProjectHandler) EstimateCost(ctx context.Context, resourceConfig map[string]interface{}, lookupEngine *lookup.Engine) (*handlers.Estimate, error) {
	return &handlers.Estimate{
		Cost:       0,
		Confidence: handlers.ConfidenceExact,
		Source:     lookup.SourceBundled,
		Details:    "Free resource - no cost",
	}, nil
}
