// Package azure provides Azure resource handlers for cost estimation.
package azure

import (
	"context"

	"github.com/raafeh/terraquote/internal/handlers"
	"github.com/raafeh/terraquote/internal/pricing/lookup"
)

// BatchAccountHandler handles cost estimation for Azure Batch Accounts.
// Batch accounts themselves are free; costs come from Batch pools (VMs).
type BatchAccountHandler struct {
	*handlers.BaseHandler
}

// NewBatchAccountHandler creates a new Azure Batch Account handler.
func NewBatchAccountHandler() *BatchAccountHandler {
	return &BatchAccountHandler{
		BaseHandler: handlers.NewBaseHandler(
			"azurerm_batch_account",
			[]string{"location"},
		),
	}
}

// EstimateCost estimates the monthly cost for an Azure Batch Account.
// Batch accounts are free; costs come from Batch pools (VMs).
func (h *BatchAccountHandler) EstimateCost(ctx context.Context, resourceConfig map[string]interface{}, lookupEngine *lookup.Engine) (*handlers.Estimate, error) {
	// Batch account itself is free.
	// Costs come from Batch pools (VMs) which are handled separately.
	return &handlers.Estimate{
		Cost:       0,
		Confidence: handlers.ConfidenceExact,
		Source:     lookup.SourceUnknown,
		Details:    "Batch account is free; costs come from Batch pools (VMs)",
	}, nil
}
