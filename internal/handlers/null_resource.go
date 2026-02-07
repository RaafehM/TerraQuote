package handlers

import (
	"context"

	"github.com/raafeh/terraquote/internal/pricing/lookup"
)

// NullResourceHandler handles cost estimation for Terraform null_resource.
// null_resource is a Terraform provider resource, not a cloud resource, so it has no cloud cost.
type NullResourceHandler struct {
	*BaseHandler
}

// NewNullResourceHandler creates a new null_resource handler.
func NewNullResourceHandler() *NullResourceHandler {
	return &NullResourceHandler{
		BaseHandler: NewBaseHandler(
			"null_resource",
			[]string{}, // No usage keys needed
		),
	}
}

// EstimateCost returns $0 with ConfidenceExact for null_resource (not a cloud resource).
func (h *NullResourceHandler) EstimateCost(ctx context.Context, resourceConfig map[string]interface{}, lookupEngine lookup.Engine) (*Estimate, error) {
	return &Estimate{
		Cost:       0,
		Confidence: ConfidenceExact,
		Source:     lookup.SourceBundled,
		Details:    "Terraform provider resource - no cloud cost",
	}, nil
}
