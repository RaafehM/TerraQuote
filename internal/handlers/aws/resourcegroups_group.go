// Package aws provides AWS resource handlers for cost estimation.
package aws

import (
	"context"

	"github.com/raafeh/terraquote/internal/handlers"
	"github.com/raafeh/terraquote/internal/pricing/lookup"
)

// ResourceGroupsGroupHandler handles cost estimation for AWS Resource Groups Group.
// Resource Groups are free resources - they incur no cost.
type ResourceGroupsGroupHandler struct {
	*handlers.BaseHandler
}

// NewResourceGroupsGroupHandler creates a new Resource Groups Group handler.
func NewResourceGroupsGroupHandler() *ResourceGroupsGroupHandler {
	return &ResourceGroupsGroupHandler{
		BaseHandler: handlers.NewBaseHandler(
			"aws_resourcegroups_group",
			[]string{}, // No usage keys needed for free resources
		),
	}
}

// EstimateCost returns $0 with ConfidenceExact for Resource Groups Group (free resource).
func (h *ResourceGroupsGroupHandler) EstimateCost(ctx context.Context, resourceConfig map[string]interface{}, lookupEngine *lookup.Engine) (*handlers.Estimate, error) {
	return &handlers.Estimate{
		Cost:       0,
		Confidence: handlers.ConfidenceExact,
		Source:     lookup.SourceBundled,
		Details:    "Free resource - no cost",
	}, nil
}
