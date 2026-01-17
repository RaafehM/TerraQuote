//go:build unit
// +build unit

package handlers_test

import (
	"context"
	"strings"
	"testing"

	"github.com/raafeh/terraquote/internal/handlers"
	"github.com/raafeh/terraquote/internal/handlers/gcp"
	"github.com/raafeh/terraquote/internal/pricing/cache"
	"github.com/raafeh/terraquote/internal/pricing/lookup"
)

func TestNewBigQueryHandler(t *testing.T) {
	handler := gcp.NewBigQueryHandler()

	if handler == nil {
		t.Fatal("gcp.NewBigQueryHandler() returned nil")
	}

	if handler.ResourceType() != "google_bigquery_dataset" {
		t.Errorf("ResourceType() = %v, want google_bigquery_dataset", handler.ResourceType())
	}
}

func TestBigQueryHandler_EstimateCost(t *testing.T) {
	ctx := context.Background()

	// Create test database and lookup engine.
	db, err := cache.NewDB(cache.Config{})
	if err != nil {
		t.Fatalf("failed to create test database: %v", err)
	}
	defer db.Close()

	lookupEngine, err := lookup.NewEngine(lookup.Config{DB: db})
	if err != nil {
		t.Fatalf("failed to create lookup engine: %v", err)
	}

	handler := gcp.NewBigQueryHandler()

	tests := []struct {
		name           string
		resourceConfig map[string]interface{}
		wantFound      bool
		wantCost       float64
		wantConfidence handlers.Confidence
	}{
		{
			name: "BigQuery dataset with location",
			resourceConfig: map[string]interface{}{
				"dataset_id": "my_dataset",
				"location":   "us-central1",
			},
			wantFound:      false, // Returns placeholder
			wantCost:       0,
			wantConfidence: handlers.ConfidenceUnknown,
		},
		{
			name: "BigQuery dataset without location (defaults to us-central1)",
			resourceConfig: map[string]interface{}{
				"dataset_id": "my_dataset",
			},
			wantFound:      false,
			wantCost:       0,
			wantConfidence: handlers.ConfidenceUnknown,
		},
		{
			name: "BigQuery dataset without dataset_id",
			resourceConfig: map[string]interface{}{
				"location": "us-central1",
			},
			wantFound:      false,
			wantCost:       0,
			wantConfidence: handlers.ConfidenceUnknown,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			estimate, err := handler.EstimateCost(ctx, tt.resourceConfig, lookupEngine)
			if err != nil {
				t.Fatalf("EstimateCost() error = %v", err)
			}

			if estimate == nil {
				t.Fatal("EstimateCost() returned nil")
			}

			if (estimate.Cost > 0) != tt.wantFound {
				t.Errorf("EstimateCost() found = %v, want %v", estimate.Cost > 0, tt.wantFound)
			}

			if estimate.Cost != tt.wantCost {
				t.Errorf("EstimateCost() Cost = %v, want %v", estimate.Cost, tt.wantCost)
			}

			if estimate.Confidence != tt.wantConfidence {
				t.Errorf("EstimateCost() Confidence = %v, want %v", estimate.Confidence, tt.wantConfidence)
			}

			// Verify that details mention usage-based costs.
			if !strings.Contains(estimate.Details, "usage-based") {
				t.Errorf("EstimateCost() Details should mention usage-based costs, got: %s", estimate.Details)
			}
		})
	}
}

func TestBigQueryHandler_extractDatasetID(t *testing.T) {
	// Note: This test requires access to unexported method extractDatasetID.
	// The test is skipped as we cannot access unexported methods from an external test package.
	t.Skip("Skipping: requires access to unexported method extractDatasetID")
}
