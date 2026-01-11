package handlers

import (
	"context"
	"fmt"

	"github.com/raafeh/terraquote/internal/pricing/lookup"
)

const (
	// ContributionURL is the URL where users can contribute new resource handlers.
	ContributionURL = "https://github.com/raafeh/terraquote"
)

// UnknownHandler handles resources that don't have a specific handler.
// It returns an estimate with ConfidenceUnknown and Cost 0, allowing.
// the estimation process to continue for other resources.
type UnknownHandler struct {
	*BaseHandler
}

// NewUnknownHandler creates a new unknown resource handler.
// This handler can be used as a fallback for any resource type.
func NewUnknownHandler() *UnknownHandler {
	return &UnknownHandler{
		BaseHandler: NewBaseHandler("unknown", []string{}),
	}
}

// EstimateCost returns an estimate with unknown confidence for resources without handlers.
// This allows the estimation process to continue gracefully without failing.
// The Details field includes a clear warning message and contribution link.
func (h *UnknownHandler) EstimateCost(ctx context.Context, resourceConfig map[string]interface{}, lookupEngine *lookup.Engine) (*Estimate, error) {
	// Extract resource type from config if available.
	resourceType := "unknown"
	if resType, ok := resourceConfig["resource_type"].(string); ok && resType != "" {
		resourceType = resType
	}

	// Create a clear warning message with contribution information.
	details := fmt.Sprintf("No handler available for resource type: %s. "+
		"To add support for this resource type, please contribute a handler at %s",
		resourceType, ContributionURL)

	return &Estimate{
		Cost:       0,
		Confidence: ConfidenceUnknown,
		Source:     lookup.SourceUnknown,
		Details:    details,
	}, nil
}
