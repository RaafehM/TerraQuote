// Package azure provides Azure resource handlers for cost estimation.
package azure

import (
	"context"

	"github.com/raafeh/terraquote/internal/handlers"
	"github.com/raafeh/terraquote/internal/pricing/lookup"
)

// RoleDefinitionHandler handles cost estimation for Azure Role Definition.
// Role Definitions are free resources - they incur no cost.
type RoleDefinitionHandler struct {
	*handlers.BaseHandler
}

// NewRoleDefinitionHandler creates a new Role Definition handler.
func NewRoleDefinitionHandler() *RoleDefinitionHandler {
	return &RoleDefinitionHandler{
		BaseHandler: handlers.NewBaseHandler(
			"azurerm_role_definition",
			[]string{}, // No usage keys needed for free resources
		),
	}
}

// EstimateCost returns $0 with ConfidenceExact for Role Definition (free resource).
func (h *RoleDefinitionHandler) EstimateCost(ctx context.Context, resourceConfig map[string]interface{}, lookupEngine *lookup.Engine) (*handlers.Estimate, error) {
	return &handlers.Estimate{
		Cost:       0,
		Confidence: handlers.ConfidenceExact,
		Source:     lookup.SourceBundled,
		Details:    "Free resource - no cost",
	}, nil
}
