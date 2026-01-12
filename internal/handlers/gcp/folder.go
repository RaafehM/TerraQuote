// Package gcp provides GCP resource handlers for cost estimation.
package gcp

import (
	"context"

	"github.com/raafeh/terraquote/internal/handlers"
	"github.com/raafeh/terraquote/internal/pricing/lookup"
)

// FolderHandler handles cost estimation for GCP Folder.
// Folders are free resources - they incur no cost.
type FolderHandler struct {
	*handlers.BaseHandler
}

// NewFolderHandler creates a new Folder handler.
func NewFolderHandler() *FolderHandler {
	return &FolderHandler{
		BaseHandler: handlers.NewBaseHandler(
			"google_folder",
			[]string{}, // No usage keys needed for free resources
		),
	}
}

// EstimateCost returns $0 with ConfidenceExact for Folder (free resource).
func (h *FolderHandler) EstimateCost(ctx context.Context, resourceConfig map[string]interface{}, lookupEngine *lookup.Engine) (*handlers.Estimate, error) {
	return &handlers.Estimate{
		Cost:       0,
		Confidence: handlers.ConfidenceExact,
		Source:     lookup.SourceBundled,
		Details:    "Free resource - no cost",
	}, nil
}
