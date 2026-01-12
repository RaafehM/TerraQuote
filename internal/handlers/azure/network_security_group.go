// Package azure provides Azure resource handlers for cost estimation.
package azure

import (
	"context"

	"github.com/raafeh/terraquote/internal/handlers"
	"github.com/raafeh/terraquote/internal/pricing/lookup"
)

// NetworkSecurityGroupHandler handles cost estimation for Azure Network Security Group.
// Network Security Groups are free resources - they incur no cost.
type NetworkSecurityGroupHandler struct {
	*handlers.BaseHandler
}

// NewNetworkSecurityGroupHandler creates a new Network Security Group handler.
func NewNetworkSecurityGroupHandler() *NetworkSecurityGroupHandler {
	return &NetworkSecurityGroupHandler{
		BaseHandler: handlers.NewBaseHandler(
			"azurerm_network_security_group",
			[]string{}, // No usage keys needed for free resources
		),
	}
}

// EstimateCost returns $0 with ConfidenceExact for Network Security Group (free resource).
func (h *NetworkSecurityGroupHandler) EstimateCost(ctx context.Context, resourceConfig map[string]interface{}, lookupEngine *lookup.Engine) (*handlers.Estimate, error) {
	return &handlers.Estimate{
		Cost:       0,
		Confidence: handlers.ConfidenceExact,
		Source:     lookup.SourceBundled,
		Details:    "Free resource - no cost",
	}, nil
}
