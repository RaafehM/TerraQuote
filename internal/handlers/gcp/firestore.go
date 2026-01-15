// Package gcp provides GCP resource handlers for cost estimation.
package gcp

import (
	"context"
	"fmt"
	"strings"

	"github.com/raafeh/terraquote/internal/handlers"
	"github.com/raafeh/terraquote/internal/pricing"
	"github.com/raafeh/terraquote/internal/pricing/lookup"
)

// FirestoreHandler handles cost estimation for Google Cloud Firestore databases.
// Firestore costs are primarily usage-based (operations + storage).
type FirestoreHandler struct {
	*handlers.BaseHandler
}

// NewFirestoreHandler creates a new Firestore handler.
func NewFirestoreHandler() *FirestoreHandler {
	return &FirestoreHandler{
		BaseHandler: handlers.NewBaseHandler(
			"google_firestore_database",
			[]string{"location_id", "database_type"},
		),
	}
}

// EstimateCost estimates the monthly cost for a Firestore database.
// Most Firestore costs are usage-based (operations + storage).
func (h *FirestoreHandler) EstimateCost(ctx context.Context, resourceConfig map[string]interface{}, lookupEngine *lookup.Engine) (*handlers.Estimate, error) {
	// Extract location ID.
	locationID, ok := getStringValue(resourceConfig, "location_id")
	if !ok || locationID == "" {
		locationID = "us-central" // Default location
	}

	// Extract database type (FIRESTORE_NATIVE, DATASTORE_MODE).
	databaseType, ok := getStringValue(resourceConfig, "type")
	if !ok {
		databaseType, _ = getStringValue(resourceConfig, "database_type")
	}
	if databaseType == "" {
		databaseType = "FIRESTORE_NATIVE" // Default
	}

	// Normalize database type.
	databaseType = strings.ToUpper(databaseType)

	// Build lookup request.
	req := lookup.Request{
		Provider: pricing.ProviderGCP,
		Service:  "firestore",
		SKU:      databaseType,
		Region:   locationID,
	}

	// Look up pricing.
	result, err := lookupEngine.Lookup(ctx, req)
	if err != nil {
		return &handlers.Estimate{
			Cost:       0,
			Confidence: handlers.ConfidenceUnknown,
			Source:     lookup.SourceUnknown,
			Details:    fmt.Sprintf("pricing lookup error: %v", err),
		}, nil
	}

	if !result.Found {
		return &handlers.Estimate{
			Cost:       0,
			Confidence: handlers.ConfidenceUnknown,
			Source:     lookup.SourceUnknown,
			Details:    fmt.Sprintf("Firestore pricing requires usage-based modeling. Database type: %s, Location: %s. Provide a usage profile with --usage-profile or --usage-file", databaseType, locationID),
		}, nil
	}

	// Return a placeholder estimate noting that costs are usage-based.
	details := fmt.Sprintf("Firestore Database - Type: %s, Location: %s. Note: Most Firestore costs are usage-based (operations + storage). Provide a usage profile with --usage-profile or --usage-file to estimate usage costs", databaseType, locationID)

	return &handlers.Estimate{
		Cost:       0, // Placeholder - requires usage data
		Confidence: handlers.ConfidenceUnknown,
		Source:     result.Source,
		Details:    details,
	}, nil
}

// UsageCostKeys returns the list of usage cost keys that this resource supports.
func (h *FirestoreHandler) UsageCostKeys() []string {
	return []string{"operations", "storage_gb"}
}
