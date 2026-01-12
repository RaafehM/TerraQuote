// Package azure provides Azure resource handlers for cost estimation.
package azure

import (
	"context"

	"github.com/raafeh/terraquote/internal/handlers"
	"github.com/raafeh/terraquote/internal/pricing/lookup"
)

// ResourceGroupHandler handles cost estimation for Azure Resource Group.
// Resource Groups are free resources - they incur no cost.
type ResourceGroupHandler struct {
	*handlers.BaseHandler
}

// NewResourceGroupHandler creates a new Resource Group handler.
func NewResourceGroupHandler() *ResourceGroupHandler {
	return &ResourceGroupHandler{
		BaseHandler: handlers.NewBaseHandler(
			"azurerm_resource_group",
			[]string{}, // No usage keys needed for free resources
		),
	}
}

// EstimateCost returns $0 with ConfidenceExact for Resource Group (free resource).
func (h *ResourceGroupHandler) EstimateCost(ctx context.Context, resourceConfig map[string]interface{}, lookupEngine *lookup.Engine) (*handlers.Estimate, error) {
	return &handlers.Estimate{
		Cost:       0,
		Confidence: handlers.ConfidenceExact,
		Source:     lookup.SourceBundled,
		Details:    "Free resource - no cost",
	}, nil
}
