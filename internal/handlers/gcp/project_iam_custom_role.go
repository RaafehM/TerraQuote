// Package gcp provides GCP resource handlers for cost estimation.
package gcp

import (
	"context"

	"github.com/raafeh/terraquote/internal/handlers"
	"github.com/raafeh/terraquote/internal/pricing/lookup"
)

// ProjectIAMCustomRoleHandler handles cost estimation for GCP ProjectIAMCustomRole.
// ProjectIAMCustomRoles are free resources - they incur no cost.
type ProjectIAMCustomRoleHandler struct {
	*handlers.BaseHandler
}

// NewProjectIAMCustomRoleHandler creates a new ProjectIAMCustomRole handler.
func NewProjectIAMCustomRoleHandler() *ProjectIAMCustomRoleHandler {
	return &ProjectIAMCustomRoleHandler{
		BaseHandler: handlers.NewBaseHandler(
			"google_project_iam_custom_role",
			[]string{}, // No usage keys needed for free resources
		),
	}
}

// EstimateCost returns $0 with ConfidenceExact for ProjectIAMCustomRole (free resource).
func (h *ProjectIAMCustomRoleHandler) EstimateCost(ctx context.Context, resourceConfig map[string]interface{}, lookupEngine lookup.Engine) (*handlers.Estimate, error) {
	return &handlers.Estimate{
		Cost:       0,
		Confidence: handlers.ConfidenceExact,
		Source:     lookup.SourceBundled,
		Details:    "Free resource - no cost",
	}, nil
}
