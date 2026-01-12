// Package azure provides Azure resource handlers for cost estimation.
package azure

import (
	"context"

	"github.com/raafeh/terraquote/internal/handlers"
	"github.com/raafeh/terraquote/internal/pricing/lookup"
)

// ManagementLockHandler handles cost estimation for Azure Management Lock.
// Management Locks are free resources - they incur no cost.
type ManagementLockHandler struct {
	*handlers.BaseHandler
}

// NewManagementLockHandler creates a new Management Lock handler.
func NewManagementLockHandler() *ManagementLockHandler {
	return &ManagementLockHandler{
		BaseHandler: handlers.NewBaseHandler(
			"azurerm_management_lock",
			[]string{}, // No usage keys needed for free resources
		),
	}
}

// EstimateCost returns $0 with ConfidenceExact for Management Lock (free resource).
func (h *ManagementLockHandler) EstimateCost(ctx context.Context, resourceConfig map[string]interface{}, lookupEngine *lookup.Engine) (*handlers.Estimate, error) {
	return &handlers.Estimate{
		Cost:       0,
		Confidence: handlers.ConfidenceExact,
		Source:     lookup.SourceBundled,
		Details:    "Free resource - no cost",
	}, nil
}
