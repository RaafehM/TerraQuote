//go:build unit
// +build unit

package handlers_test

import (
	"context"
	"testing"

	"github.com/raafeh/terraquote/internal/handlers"
	"github.com/raafeh/terraquote/internal/handlers/aws"
	"github.com/raafeh/terraquote/internal/pricing"
	"github.com/raafeh/terraquote/internal/pricing/cache"
	"github.com/raafeh/terraquote/internal/pricing/lookup"
)

func TestNewGlacierHandler(t *testing.T) {
	handler := aws.NewGlacierHandler()

	if handler == nil {
		t.Fatal("NewGlacierHandler() returned nil")
	}

	if handler.ResourceType() != "aws_glacier_vault" {
		t.Errorf("ResourceType() = %v, want aws_glacier_vault", handler.ResourceType())
	}

	keys := handler.UsageKeys()
	expectedKeys := []string{"region"}
	if len(keys) != len(expectedKeys) {
		t.Errorf("UsageKeys() length = %v, want %v", len(keys), len(expectedKeys))
	}

	usageCostKeys := handler.UsageCostKeys()
	expectedUsageCostKeys := []string{"storage_gb", "retrieval_requests"}
	if len(usageCostKeys) != len(expectedUsageCostKeys) {
		t.Errorf("UsageCostKeys() length = %v, want %v", len(usageCostKeys), len(expectedUsageCostKeys))
	}
}

func TestGlacierHandler_EstimateCost(t *testing.T) {
	ctx := context.Background()

	// Create test database and lookup engine.
	db, err := cache.NewDB(cache.Config{})
	if err != nil {
		t.Fatalf("failed to create test database: %v", err)
	}

	// Insert test pricing data for Glacier storage.
	storagePrice := pricing.Price{
		Provider: "aws",
		Service:  "glacier",
		SKU:      "storage",
		Region:   "us-east-1",
		Amount:   0.004, // $0.004 per GB-month
		Unit:     "GB-Mo",
	}
	if err := db.InsertPricingEntry(storagePrice); err != nil {
		t.Fatalf("failed to insert storage price: %v", err)
	}

	lookupEngine, err := lookup.NewEngine(lookup.Config{DB: db})
	if err != nil {
		t.Fatalf("failed to create lookup engine: %v", err)
	}

	handler := aws.NewGlacierHandler()

	tests := []struct {
		name           string
		resourceConfig map[string]interface{}
		wantFound      bool
		wantConfidence handlers.Confidence
	}{
		{
			name: "Glacier vault with pricing found",
			resourceConfig: map[string]interface{}{
				"region": "us-east-1",
			},
			wantFound:      true,
			wantConfidence: handlers.ConfidenceEstimate,
		},
		{
			name: "Glacier vault with no pricing found",
			resourceConfig: map[string]interface{}{
				"region": "us-west-2",
			},
			wantFound:      false,
			wantConfidence: handlers.ConfidenceUnknown,
		},
		{
			name: "region from provider config",
			resourceConfig: map[string]interface{}{
				"provider": map[string]interface{}{
					"region": "us-east-1",
				},
			},
			wantFound:      true,
			wantConfidence: handlers.ConfidenceEstimate,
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

			if (estimate.Confidence != handlers.ConfidenceUnknown) != tt.wantFound {
				t.Errorf("EstimateCost() found = %v, want %v", estimate.Confidence != handlers.ConfidenceUnknown, tt.wantFound)
			}

			if estimate.Confidence != tt.wantConfidence {
				t.Errorf("EstimateCost() Confidence = %v, want %v", estimate.Confidence, tt.wantConfidence)
			}
		})
	}
}
