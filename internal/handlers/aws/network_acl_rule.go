// Package aws provides AWS resource handlers for cost estimation.
package aws

import (
	"context"

	"github.com/raafeh/terraquote/internal/handlers"
	"github.com/raafeh/terraquote/internal/pricing/lookup"
)

// NetworkACLRuleHandler handles cost estimation for AWS Network ACL Rule.
// Network ACL Rules are free resources - they incur no cost.
type NetworkACLRuleHandler struct {
	*handlers.BaseHandler
}

// NewNetworkACLRuleHandler creates a new Network ACL Rule handler.
func NewNetworkACLRuleHandler() *NetworkACLRuleHandler {
	return &NetworkACLRuleHandler{
		BaseHandler: handlers.NewBaseHandler(
			"aws_network_acl_rule",
			[]string{}, // No usage keys needed for free resources
		),
	}
}

// EstimateCost returns $0 with ConfidenceExact for Network ACL Rule (free resource).
func (h *NetworkACLRuleHandler) EstimateCost(ctx context.Context, resourceConfig map[string]interface{}, lookupEngine *lookup.Engine) (*handlers.Estimate, error) {
	return &handlers.Estimate{
		Cost:       0,
		Confidence: handlers.ConfidenceExact,
		Source:     lookup.SourceBundled,
		Details:    "Free resource - no cost",
	}, nil
}
