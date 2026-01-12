// Package aws provides AWS resource handlers for cost estimation.
package aws

import (
	"context"

	"github.com/raafeh/terraquote/internal/handlers"
	"github.com/raafeh/terraquote/internal/pricing/lookup"
)

// NetworkACLHandler handles cost estimation for AWS Network ACL.
// Network ACLs are free resources - they incur no cost.
type NetworkACLHandler struct {
	*handlers.BaseHandler
}

// NewNetworkACLHandler creates a new Network ACL handler.
func NewNetworkACLHandler() *NetworkACLHandler {
	return &NetworkACLHandler{
		BaseHandler: handlers.NewBaseHandler(
			"aws_network_acl",
			[]string{}, // No usage keys needed for free resources
		),
	}
}

// EstimateCost returns $0 with ConfidenceExact for Network ACL (free resource).
func (h *NetworkACLHandler) EstimateCost(ctx context.Context, resourceConfig map[string]interface{}, lookupEngine *lookup.Engine) (*handlers.Estimate, error) {
	return &handlers.Estimate{
		Cost:       0,
		Confidence: handlers.ConfidenceExact,
		Source:     lookup.SourceBundled,
		Details:    "Free resource - no cost",
	}, nil
}
