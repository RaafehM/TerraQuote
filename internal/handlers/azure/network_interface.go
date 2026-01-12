// Package azure provides Azure resource handlers for cost estimation.
package azure

import (
	"context"

	"github.com/raafeh/terraquote/internal/handlers"
	"github.com/raafeh/terraquote/internal/pricing/lookup"
)

// NetworkInterfaceHandler handles cost estimation for Azure Network Interface.
// Network Interfaces are free resources - they incur no cost.
type NetworkInterfaceHandler struct {
	*handlers.BaseHandler
}

// NewNetworkInterfaceHandler creates a new Network Interface handler.
func NewNetworkInterfaceHandler() *NetworkInterfaceHandler {
	return &NetworkInterfaceHandler{
		BaseHandler: handlers.NewBaseHandler(
			"azurerm_network_interface",
			[]string{}, // No usage keys needed for free resources
		),
	}
}

// EstimateCost returns $0 with ConfidenceExact for Network Interface (free resource).
func (h *NetworkInterfaceHandler) EstimateCost(ctx context.Context, resourceConfig map[string]interface{}, lookupEngine *lookup.Engine) (*handlers.Estimate, error) {
	return &handlers.Estimate{
		Cost:       0,
		Confidence: handlers.ConfidenceExact,
		Source:     lookup.SourceBundled,
		Details:    "Free resource - no cost",
	}, nil
}
