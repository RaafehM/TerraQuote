// Package aws provides AWS resource handlers for cost estimation.
package aws

import (
	"context"

	"github.com/raafeh/terraquote/internal/handlers"
	"github.com/raafeh/terraquote/internal/pricing/lookup"
)

// BatchJobQueueHandler handles cost estimation for AWS Batch job queues.
// Job queues themselves are free; costs come from the compute environment.
type BatchJobQueueHandler struct {
	*handlers.BaseHandler
}

// NewBatchJobQueueHandler creates a new Batch job queue handler.
func NewBatchJobQueueHandler() *BatchJobQueueHandler {
	return &BatchJobQueueHandler{
		BaseHandler: handlers.NewBaseHandler(
			"aws_batch_job_queue",
			[]string{"region"},
		),
	}
}

// EstimateCost estimates the monthly cost for an AWS Batch job queue.
// Job queues are free; this handler returns $0 with ConfidenceExact.
func (h *BatchJobQueueHandler) EstimateCost(ctx context.Context, resourceConfig map[string]interface{}, lookupEngine *lookup.Engine) (*handlers.Estimate, error) {
	return &handlers.Estimate{
		Cost:       0,
		Confidence: handlers.ConfidenceExact,
		Source:     lookup.SourceUnknown,
		Details:    "Batch job queue is free; costs come from the compute environment",
	}, nil
}
