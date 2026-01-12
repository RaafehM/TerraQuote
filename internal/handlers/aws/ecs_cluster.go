// Package aws provides AWS resource handlers for cost estimation.
package aws

import (
	"context"

	"github.com/raafeh/terraquote/internal/handlers"
	"github.com/raafeh/terraquote/internal/pricing/lookup"
)

// ECSClusterHandler handles cost estimation for AWS ECS clusters.
// ECS clusters themselves are free; costs come from the underlying compute resources (EC2 or Fargate).
type ECSClusterHandler struct {
	*handlers.BaseHandler
}

// NewECSClusterHandler creates a new ECS cluster handler.
func NewECSClusterHandler() *ECSClusterHandler {
	return &ECSClusterHandler{
		BaseHandler: handlers.NewBaseHandler(
			"aws_ecs_cluster",
			[]string{"region"},
		),
	}
}

// EstimateCost estimates the monthly cost for an AWS ECS cluster.
// ECS clusters are free; this handler returns $0 with ConfidenceExact.
func (h *ECSClusterHandler) EstimateCost(ctx context.Context, resourceConfig map[string]interface{}, lookupEngine *lookup.Engine) (*handlers.Estimate, error) {
	return &handlers.Estimate{
		Cost:       0,
		Confidence: handlers.ConfidenceExact,
		Source:     lookup.SourceUnknown,
		Details:    "ECS cluster is free; costs come from underlying compute resources (EC2 instances or Fargate tasks)",
	}, nil
}
