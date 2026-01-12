// Package aws provides AWS resource handlers for cost estimation.
package aws

import (
	"context"

	"github.com/raafeh/terraquote/internal/handlers"
	"github.com/raafeh/terraquote/internal/pricing/lookup"
)

// SecurityGroupHandler handles cost estimation for AWS Security Group.
// Security Groups are free resources - they incur no cost.
type SecurityGroupHandler struct {
	*handlers.BaseHandler
}

// NewSecurityGroupHandler creates a new Security Group handler.
func NewSecurityGroupHandler() *SecurityGroupHandler {
	return &SecurityGroupHandler{
		BaseHandler: handlers.NewBaseHandler(
			"aws_security_group",
			[]string{}, // No usage keys needed for free resources
		),
	}
}

// EstimateCost returns $0 with ConfidenceExact for Security Group (free resource).
func (h *SecurityGroupHandler) EstimateCost(ctx context.Context, resourceConfig map[string]interface{}, lookupEngine *lookup.Engine) (*handlers.Estimate, error) {
	return &handlers.Estimate{
		Cost:       0,
		Confidence: handlers.ConfidenceExact,
		Source:     lookup.SourceBundled,
		Details:    "Free resource - no cost",
	}, nil
}
