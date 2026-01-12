// Package azure provides Azure resource handlers for cost estimation.
package azure

import (
	"context"

	"github.com/raafeh/terraquote/internal/handlers"
	"github.com/raafeh/terraquote/internal/pricing/lookup"
)

// UserAssignedIdentityHandler handles cost estimation for Azure User Assigned Identity.
// User Assigned Identities are free resources - they incur no cost.
type UserAssignedIdentityHandler struct {
	*handlers.BaseHandler
}

// NewUserAssignedIdentityHandler creates a new User Assigned Identity handler.
func NewUserAssignedIdentityHandler() *UserAssignedIdentityHandler {
	return &UserAssignedIdentityHandler{
		BaseHandler: handlers.NewBaseHandler(
			"azurerm_user_assigned_identity",
			[]string{}, // No usage keys needed for free resources
		),
	}
}

// EstimateCost returns $0 with ConfidenceExact for User Assigned Identity (free resource).
func (h *UserAssignedIdentityHandler) EstimateCost(ctx context.Context, resourceConfig map[string]interface{}, lookupEngine *lookup.Engine) (*handlers.Estimate, error) {
	return &handlers.Estimate{
		Cost:       0,
		Confidence: handlers.ConfidenceExact,
		Source:     lookup.SourceBundled,
		Details:    "Free resource - no cost",
	}, nil
}
