// Package aws provides AWS resource handlers for cost estimation.
package aws

import (
	"context"

	"github.com/raafeh/terraquote/internal/handlers"
	"github.com/raafeh/terraquote/internal/pricing/lookup"
)

// IAMRolePolicyAttachmentHandler handles cost estimation for AWS IAM Role Policy Attachment.
// IAM Role Policy Attachments are free resources - they incur no cost.
type IAMRolePolicyAttachmentHandler struct {
	*handlers.BaseHandler
}

// NewIAMRolePolicyAttachmentHandler creates a new IAM Role Policy Attachment handler.
func NewIAMRolePolicyAttachmentHandler() *IAMRolePolicyAttachmentHandler {
	return &IAMRolePolicyAttachmentHandler{
		BaseHandler: handlers.NewBaseHandler(
			"aws_iam_role_policy_attachment",
			[]string{}, // No usage keys needed for free resources
		),
	}
}

// EstimateCost returns $0 with ConfidenceExact for IAM Role Policy Attachment (free resource).
func (h *IAMRolePolicyAttachmentHandler) EstimateCost(ctx context.Context, resourceConfig map[string]interface{}, lookupEngine *lookup.Engine) (*handlers.Estimate, error) {
	return &handlers.Estimate{
		Cost:       0,
		Confidence: handlers.ConfidenceExact,
		Source:     lookup.SourceBundled,
		Details:    "Free resource - no cost",
	}, nil
}
