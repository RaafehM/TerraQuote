// Package azure provides Azure resource handlers for cost estimation.
package azure

import (
	"context"

	"github.com/raafeh/terraquote/internal/handlers"
	"github.com/raafeh/terraquote/internal/pricing/lookup"
)

// NetworkSecurityRuleHandler handles cost estimation for Azure Network Security Rule.
// Network Security Rules are free resources - they incur no cost.
type NetworkSecurityRuleHandler struct {
	*handlers.BaseHandler
}

// NewNetworkSecurityRuleHandler creates a new Network Security Rule handler.
func NewNetworkSecurityRuleHandler() *NetworkSecurityRuleHandler {
	return &NetworkSecurityRuleHandler{
		BaseHandler: handlers.NewBaseHandler(
			"azurerm_network_security_rule",
			[]string{}, // No usage keys needed for free resources
		),
	}
}

// EstimateCost returns $0 with ConfidenceExact for Network Security Rule (free resource).
func (h *NetworkSecurityRuleHandler) EstimateCost(ctx context.Context, resourceConfig map[string]interface{}, lookupEngine *lookup.Engine) (*handlers.Estimate, error) {
	return &handlers.Estimate{
		Cost:       0,
		Confidence: handlers.ConfidenceExact,
		Source:     lookup.SourceBundled,
		Details:    "Free resource - no cost",
	}, nil
}
