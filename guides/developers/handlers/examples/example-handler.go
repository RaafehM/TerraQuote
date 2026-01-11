package examples

import (
	"context"

	"github.com/raafeh/terraquote/internal/handlers"
	"github.com/raafeh/terraquote/internal/pricing/lookup"
)

// ExampleHandler shows a minimal handler structure for docs.
type ExampleHandler struct {
	*handlers.BaseHandler
}

// NewExampleHandler constructs a handler with usage keys and usage cost keys.
func NewExampleHandler() *ExampleHandler {
	return &ExampleHandler{
		BaseHandler: handlers.NewBaseHandlerWithUsageCostKeys(
			"aws_example_resource",
			[]string{"instance_type", "region"},
			[]string{"requests", "storage_gb"},
		),
	}
}

// EstimateCost demonstrates the shape of an implementation.
func (h *ExampleHandler) EstimateCost(ctx context.Context, resourceConfig map[string]interface{}, engine *lookup.Engine) (*handlers.Estimate, error) {
	// In real code, extract attributes, query pricing via engine, and return Estimate.
	return &handlers.Estimate{
		Cost:       0.0,
		Confidence: handlers.ConfidenceEstimate,
		Source:     handlers.SourceUnknown,
		Details:    "example handler placeholder",
	}, nil
}
