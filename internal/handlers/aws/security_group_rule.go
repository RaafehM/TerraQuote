// Package aws provides AWS resource handlers for cost estimation.
package aws

import (
	"context"

	"github.com/raafeh/terraquote/internal/handlers"
	"github.com/raafeh/terraquote/internal/pricing/lookup"
)

// SecurityGroupRuleHandler handles cost estimation for AWS Security Group Rule.
// Security Group Rules are free resources - they incur no cost.
type SecurityGroupRuleHandler struct {
	*handlers.BaseHandler
}

// NewSecurityGroupRuleHandler creates a new Security Group Rule handler.
func NewSecurityGroupRuleHandler() *SecurityGroupRuleHandler {
	return &SecurityGroupRuleHandler{
		BaseHandler: handlers.NewBaseHandler(
			"aws_security_group_rule",
			[]string{}, // No usage keys needed for free resources
		),
	}
}

// EstimateCost returns $0 with ConfidenceExact for Security Group Rule (free resource).
func (h *SecurityGroupRuleHandler) EstimateCost(ctx context.Context, resourceConfig map[string]interface{}, lookupEngine *lookup.Engine) (*handlers.Estimate, error) {
	return &handlers.Estimate{
		Cost:       0,
		Confidence: handlers.ConfidenceExact,
		Source:     lookup.SourceBundled,
		Details:    "Free resource - no cost",
	}, nil
}
