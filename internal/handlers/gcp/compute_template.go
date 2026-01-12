// Package gcp provides GCP resource handlers for cost estimation.
package gcp

import (
	"context"

	"github.com/raafeh/terraquote/internal/handlers"
	"github.com/raafeh/terraquote/internal/pricing/lookup"
)

// ComputeTemplateHandler handles cost estimation for GCP Compute Instance Templates.
// Instance templates themselves are free; costs come from instances created using the template.
type ComputeTemplateHandler struct {
	*handlers.BaseHandler
}

// NewComputeTemplateHandler creates a new GCP Compute Instance Template handler.
func NewComputeTemplateHandler() *ComputeTemplateHandler {
	return &ComputeTemplateHandler{
		BaseHandler: handlers.NewBaseHandler(
			"google_compute_instance_template",
			[]string{"machine_type", "zone"},
		),
	}
}

// EstimateCost estimates the monthly cost for a GCP Compute Instance Template.
// Instance templates are free; costs are incurred when instances are created from the template.
func (h *ComputeTemplateHandler) EstimateCost(ctx context.Context, resourceConfig map[string]interface{}, lookupEngine *lookup.Engine) (*handlers.Estimate, error) {
	// Instance templates are free; costs come from instances using the template.
	return &handlers.Estimate{
		Cost:       0,
		Confidence: handlers.ConfidenceExact,
		Source:     lookup.SourceUnknown,
		Details:    "Instance template is free; costs are incurred when instances are created from this template",
	}, nil
}
