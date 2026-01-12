// Package aws provides AWS resource handlers for cost estimation.
package aws

import (
	"context"

	"github.com/raafeh/terraquote/internal/handlers"
	"github.com/raafeh/terraquote/internal/pricing/lookup"
)

// IAMUserPolicyAttachmentHandler handles cost estimation for AWS IAM User Policy Attachment.
// IAM User Policy Attachments are free resources - they incur no cost.
type IAMUserPolicyAttachmentHandler struct {
	*handlers.BaseHandler
}

// NewIAMUserPolicyAttachmentHandler creates a new IAM User Policy Attachment handler.
func NewIAMUserPolicyAttachmentHandler() *IAMUserPolicyAttachmentHandler {
	return &IAMUserPolicyAttachmentHandler{
		BaseHandler: handlers.NewBaseHandler(
			"aws_iam_user_policy_attachment",
			[]string{}, // No usage keys needed for free resources
		),
	}
}

// EstimateCost returns $0 with ConfidenceExact for IAM User Policy Attachment (free resource).
func (h *IAMUserPolicyAttachmentHandler) EstimateCost(ctx context.Context, resourceConfig map[string]interface{}, lookupEngine *lookup.Engine) (*handlers.Estimate, error) {
	return &handlers.Estimate{
		Cost:       0,
		Confidence: handlers.ConfidenceExact,
		Source:     lookup.SourceBundled,
		Details:    "Free resource - no cost",
	}, nil
}
