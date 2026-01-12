// Package aws provides AWS resource handlers for cost estimation.
package aws

import (
	"context"

	"github.com/raafeh/terraquote/internal/handlers"
	"github.com/raafeh/terraquote/internal/pricing/lookup"
)

// IAMGroupPolicyAttachmentHandler handles cost estimation for AWS IAM Group Policy Attachment.
// IAM Group Policy Attachments are free resources - they incur no cost.
type IAMGroupPolicyAttachmentHandler struct {
	*handlers.BaseHandler
}

// NewIAMGroupPolicyAttachmentHandler creates a new IAM Group Policy Attachment handler.
func NewIAMGroupPolicyAttachmentHandler() *IAMGroupPolicyAttachmentHandler {
	return &IAMGroupPolicyAttachmentHandler{
		BaseHandler: handlers.NewBaseHandler(
			"aws_iam_group_policy_attachment",
			[]string{}, // No usage keys needed for free resources
		),
	}
}

// EstimateCost returns $0 with ConfidenceExact for IAM Group Policy Attachment (free resource).
func (h *IAMGroupPolicyAttachmentHandler) EstimateCost(ctx context.Context, resourceConfig map[string]interface{}, lookupEngine *lookup.Engine) (*handlers.Estimate, error) {
	return &handlers.Estimate{
		Cost:       0,
		Confidence: handlers.ConfidenceExact,
		Source:     lookup.SourceBundled,
		Details:    "Free resource - no cost",
	}, nil
}
