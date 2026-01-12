// Package azure provides Azure resource handlers for cost estimation.
package azure

import (
	"context"

	"github.com/raafeh/terraquote/internal/handlers"
	"github.com/raafeh/terraquote/internal/pricing/lookup"
)

// RoleAssignmentHandler handles cost estimation for Azure Role Assignment.
// Role Assignments are free resources - they incur no cost.
type RoleAssignmentHandler struct {
	*handlers.BaseHandler
}

// NewRoleAssignmentHandler creates a new Role Assignment handler.
func NewRoleAssignmentHandler() *RoleAssignmentHandler {
	return &RoleAssignmentHandler{
		BaseHandler: handlers.NewBaseHandler(
			"azurerm_role_assignment",
			[]string{}, // No usage keys needed for free resources
		),
	}
}

// EstimateCost returns $0 with ConfidenceExact for Role Assignment (free resource).
func (h *RoleAssignmentHandler) EstimateCost(ctx context.Context, resourceConfig map[string]interface{}, lookupEngine *lookup.Engine) (*handlers.Estimate, error) {
	return &handlers.Estimate{
		Cost:       0,
		Confidence: handlers.ConfidenceExact,
		Source:     lookup.SourceBundled,
		Details:    "Free resource - no cost",
	}, nil
}
