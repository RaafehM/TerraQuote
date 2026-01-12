// Package gcp provides GCP resource handlers for cost estimation.
package gcp

import (
	"context"

	"github.com/raafeh/terraquote/internal/handlers"
	"github.com/raafeh/terraquote/internal/pricing/lookup"
)

// ProjectIAMPolicyHandler handles cost estimation for GCP ProjectIAMPolicy.
// ProjectIAMPolicys are free resources - they incur no cost.
type ProjectIAMPolicyHandler struct {
	*handlers.BaseHandler
}

// NewProjectIAMPolicyHandler creates a new ProjectIAMPolicy handler.
func NewProjectIAMPolicyHandler() *ProjectIAMPolicyHandler {
	return &ProjectIAMPolicyHandler{
		BaseHandler: handlers.NewBaseHandler(
			"google_project_iam_policy",
			[]string{}, // No usage keys needed for free resources
		),
	}
}

// EstimateCost returns $0 with ConfidenceExact for ProjectIAMPolicy (free resource).
func (h *ProjectIAMPolicyHandler) EstimateCost(ctx context.Context, resourceConfig map[string]interface{}, lookupEngine *lookup.Engine) (*handlers.Estimate, error) {
	return &handlers.Estimate{
		Cost:       0,
		Confidence: handlers.ConfidenceExact,
		Source:     lookup.SourceBundled,
		Details:    "Free resource - no cost",
	}, nil
}
