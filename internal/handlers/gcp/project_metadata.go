// Package gcp provides GCP resource handlers for cost estimation.
package gcp

import (
	"context"

	"github.com/raafeh/terraquote/internal/handlers"
	"github.com/raafeh/terraquote/internal/pricing/lookup"
)

// ProjectMetadataHandler handles cost estimation for GCP ProjectMetadata.
// ProjectMetadatas are free resources - they incur no cost.
type ProjectMetadataHandler struct {
	*handlers.BaseHandler
}

// NewProjectMetadataHandler creates a new ProjectMetadata handler.
func NewProjectMetadataHandler() *ProjectMetadataHandler {
	return &ProjectMetadataHandler{
		BaseHandler: handlers.NewBaseHandler(
			"google_project_metadata",
			[]string{}, // No usage keys needed for free resources
		),
	}
}

// EstimateCost returns $0 with ConfidenceExact for ProjectMetadata (free resource).
func (h *ProjectMetadataHandler) EstimateCost(ctx context.Context, resourceConfig map[string]interface{}, lookupEngine *lookup.Engine) (*handlers.Estimate, error) {
	return &handlers.Estimate{
		Cost:       0,
		Confidence: handlers.ConfidenceExact,
		Source:     lookup.SourceBundled,
		Details:    "Free resource - no cost",
	}, nil
}
