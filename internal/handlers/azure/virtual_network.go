// Package azure provides Azure resource handlers for cost estimation.
package azure

import (
	"context"

	"github.com/raafeh/terraquote/internal/handlers"
	"github.com/raafeh/terraquote/internal/pricing/lookup"
)

// VirtualNetworkHandler handles cost estimation for Azure Virtual Network.
// Virtual Networks are free resources - they incur no cost.
type VirtualNetworkHandler struct {
	*handlers.BaseHandler
}

// NewVirtualNetworkHandler creates a new Virtual Network handler.
func NewVirtualNetworkHandler() *VirtualNetworkHandler {
	return &VirtualNetworkHandler{
		BaseHandler: handlers.NewBaseHandler(
			"azurerm_virtual_network",
			[]string{}, // No usage keys needed for free resources
		),
	}
}

// EstimateCost returns $0 with ConfidenceExact for Virtual Network (free resource).
func (h *VirtualNetworkHandler) EstimateCost(ctx context.Context, resourceConfig map[string]interface{}, lookupEngine *lookup.Engine) (*handlers.Estimate, error) {
	return &handlers.Estimate{
		Cost:       0,
		Confidence: handlers.ConfidenceExact,
		Source:     lookup.SourceBundled,
		Details:    "Free resource - no cost",
	}, nil
}
