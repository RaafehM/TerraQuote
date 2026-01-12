// Package aws provides AWS resource handlers for cost estimation.
package aws

import (
	"context"

	"github.com/raafeh/terraquote/internal/handlers"
	"github.com/raafeh/terraquote/internal/pricing/lookup"
)

// ECRLifecyclePolicyHandler handles cost estimation for AWS ECR lifecycle policies.
// Lifecycle policies have no direct cost but affect storage costs by managing image retention.
type ECRLifecyclePolicyHandler struct {
	*handlers.BaseHandler
}

// NewECRLifecyclePolicyHandler creates a new ECR lifecycle policy handler.
func NewECRLifecyclePolicyHandler() *ECRLifecyclePolicyHandler {
	return &ECRLifecyclePolicyHandler{
		BaseHandler: handlers.NewBaseHandler(
			"aws_ecr_lifecycle_policy",
			[]string{}, // No usage keys needed for free resources
		),
	}
}

// EstimateCost returns $0 with ConfidenceExact for ECR lifecycle policy (no direct cost).
// Lifecycle policies reduce storage costs by automatically deleting old images,
// but the policy itself has no cost.
func (h *ECRLifecyclePolicyHandler) EstimateCost(ctx context.Context, resourceConfig map[string]interface{}, lookupEngine *lookup.Engine) (*handlers.Estimate, error) {
	return &handlers.Estimate{
		Cost:       0,
		Confidence: handlers.ConfidenceExact,
		Source:     lookup.SourceBundled,
		Details:    "ECR lifecycle policy - no direct cost (reduces storage costs by managing image retention)",
	}, nil
}
