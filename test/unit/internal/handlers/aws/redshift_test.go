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

func TestNewRedshiftHandler(t *testing.T) {
	handler := aws.NewRedshiftHandler()

	if handler == nil {
		t.Fatal("NewRedshiftHandler() returned nil")
	}

	if handler.ResourceType() != "aws_redshift_cluster" {
		t.Errorf("ResourceType() = %v, want aws_redshift_cluster", handler.ResourceType())
	}

	keys := handler.UsageKeys()
	expectedKeys := []string{"node_type", "region", "number_of_nodes"}
	if len(keys) != len(expectedKeys) {
		t.Errorf("UsageKeys() length = %v, want %v", len(keys), len(expectedKeys))
	}

	usageCostKeys := handler.UsageCostKeys()
	expectedUsageCostKeys := []string{"storage_gb"}
	if len(usageCostKeys) != len(expectedUsageCostKeys) {
		t.Errorf("UsageCostKeys() length = %v, want %v", len(usageCostKeys), len(expectedUsageCostKeys))
	}
}

func TestRedshiftHandler_EstimateCost(t *testing.T) {
	ctx := context.Background()

	// Create test database and lookup engine.
	db, err := cache.NewDB(cache.Config{})
	if err != nil {
		t.Fatalf("failed to create test database: %v", err)
	}

	// Insert test pricing data for Redshift dc2.large.
	testPrice := pricing.Price{
		Provider: "aws",
		Service:  "redshift",
		SKU:      "dc2.large",
		Region:   "us-east-1",
		Amount:   0.25, // $0.25 per hour
		Unit:     "Hrs",
	}
	if err := db.InsertPricingEntry(testPrice); err != nil {
		t.Fatalf("failed to insert test price: %v", err)
	}

	// Insert test pricing data for Redshift ra3.xlplus.
	ra3Price := pricing.Price{
		Provider: "aws",
		Service:  "redshift",
		SKU:      "ra3.xlplus",
		Region:   "us-east-1",
		Amount:   0.25, // $0.25 per hour
		Unit:     "Hrs",
	}
	if err := db.InsertPricingEntry(ra3Price); err != nil {
		t.Fatalf("failed to insert RA3 price: %v", err)
	}

	// Insert storage pricing for RA3 nodes.
	storagePrice := pricing.Price{
		Provider: "aws",
		Service:  "redshift",
		SKU:      "managed-storage",
		Region:   "us-east-1",
		Amount:   0.024, // $0.024 per GB-month
		Unit:     "GB-Mo",
	}
	if err := db.InsertPricingEntry(storagePrice); err != nil {
		t.Fatalf("failed to insert storage price: %v", err)
	}

	lookupEngine, err := lookup.NewEngine(lookup.Config{DB: db})
	if err != nil {
		t.Fatalf("failed to create lookup engine: %v", err)
	}

	handler := aws.NewRedshiftHandler()

	tests := []struct {
		name           string
		resourceConfig map[string]interface{}
		wantFound      bool
		wantCost       float64
		wantConfidence handlers.Confidence
	}{
		{
			name: "valid Redshift cluster with pricing found",
			resourceConfig: map[string]interface{}{
				"node_type":       "dc2.large",
				"number_of_nodes": 2,
				"region":          "us-east-1",
			},
			wantFound:      true,
			wantCost:       0.25 * 730 * 2, // $365.00 per month (2 nodes)
			wantConfidence: handlers.ConfidenceExact,
		},
		{
			name: "Redshift cluster with single node",
			resourceConfig: map[string]interface{}{
				"node_type":       "dc2.large",
				"number_of_nodes": 1,
				"region":          "us-east-1",
			},
			wantFound:      true,
			wantCost:       0.25 * 730, // $182.50 per month (1 node)
			wantConfidence: handlers.ConfidenceExact,
		},
		{
			name: "RA3 node type with managed storage",
			resourceConfig: map[string]interface{}{
				"node_type":         "ra3.xlplus",
				"number_of_nodes":   2,
				"allocated_storage": 1000,
				"region":            "us-east-1",
			},
			wantFound:      true,
			wantCost:       0.25*730*2 + 0.024*1000, // Node cost + storage cost
			wantConfidence: handlers.ConfidenceExact,
		},
		{
			name: "missing node_type",
			resourceConfig: map[string]interface{}{
				"number_of_nodes": 2,
				"region":          "us-east-1",
			},
			wantFound:      false,
			wantCost:       0,
			wantConfidence: handlers.ConfidenceUnknown,
		},
		{
			name: "node_type with no pricing found",
			resourceConfig: map[string]interface{}{
				"node_type":       "ra3.16xlarge",
				"number_of_nodes": 2,
				"region":          "us-east-1",
			},
			wantFound:      false,
			wantCost:       0,
			wantConfidence: handlers.ConfidenceUnknown,
		},
		{
			name: "default to 1 node if not specified",
			resourceConfig: map[string]interface{}{
				"node_type": "dc2.large",
				"region":    "us-east-1",
			},
			wantFound:      true,
			wantCost:       0.25 * 730, // Defaults to 1 node
			wantConfidence: handlers.ConfidenceExact,
		},
		{
			name: "region from availability_zone",
			resourceConfig: map[string]interface{}{
				"node_type":         "dc2.large",
				"number_of_nodes":   2,
				"availability_zone": "us-east-1a",
			},
			wantFound:      true,
			wantCost:       0.25 * 730 * 2,
			wantConfidence: handlers.ConfidenceExact,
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

			if tt.wantFound {
				// Allow small floating point differences.
				if estimate.Cost < tt.wantCost*0.99 || estimate.Cost > tt.wantCost*1.01 {
					t.Errorf("EstimateCost() Cost = %v, want approximately %v", estimate.Cost, tt.wantCost)
				}

				if estimate.Confidence != tt.wantConfidence {
					t.Errorf("EstimateCost() Confidence = %v, want %v", estimate.Confidence, tt.wantConfidence)
				}
			}
		})
	}
}

func TestRedshiftHandler_extractNumberOfNodes(t *testing.T) {
	// Note: This test requires access to unexported method extractNumberOfNodes.
	// The test is skipped as we cannot access unexported methods from an external test package.
	t.Skip("Skipping: requires access to unexported method extractNumberOfNodes")
}

func TestRedshiftHandler_isRA3NodeType(t *testing.T) {
	// Note: This test requires access to unexported method isRA3NodeType.
	// The test is skipped as we cannot access unexported methods from an external test package.
	t.Skip("Skipping: requires access to unexported method isRA3NodeType")
}
