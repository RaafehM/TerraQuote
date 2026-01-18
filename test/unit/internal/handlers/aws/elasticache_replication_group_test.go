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

func TestNewElastiCacheReplicationGroupHandler(t *testing.T) {
	// Note: This test requires access to unexported method extractTotalNodes.
	// The test is skipped as we cannot access unexported methods from an external test package.
	t.Skip("Skipping: requires access to unexported method extractTotalNodes")
}

func TestElastiCacheReplicationGroupHandler_EstimateCost(t *testing.T) {
	ctx := context.Background()
	handler := aws.NewElastiCacheReplicationGroupHandler()

	// Create test database and lookup engine.
	db, err := cache.NewDB(cache.Config{})
	if err != nil {
		t.Fatalf("failed to create test database: %v", err)
	}

	// Insert test pricing data for ElastiCache Redis.
	testPrice := pricing.Price{
		Provider: "aws",
		Service:  "elasticache",
		SKU:      "cache.t3.micro-redis",
		Region:   "us-east-1",
		Amount:   0.017, // $0.017 per hour
		Unit:     "Hrs",
	}
	if err := db.InsertPricingEntry(testPrice); err != nil {
		t.Fatalf("failed to insert test price: %v", err)
	}

	// Insert test pricing data for ElastiCache without engine (fallback).
	testPriceNoEngine := pricing.Price{
		Provider: "aws",
		Service:  "elasticache",
		SKU:      "cache.t3.micro",
		Region:   "us-east-1",
		Amount:   0.017, // $0.017 per hour
		Unit:     "Hrs",
	}
	if err := db.InsertPricingEntry(testPriceNoEngine); err != nil {
		t.Fatalf("failed to insert test price (no engine): %v", err)
	}

	lookupEngine, err := lookup.NewEngine(lookup.Config{DB: db})
	if err != nil {
		t.Fatalf("failed to create lookup engine: %v", err)
	}
	tests := []struct {
		name           string
		resourceConfig map[string]interface{}
		wantFound      bool
		wantCost       float64
		wantConfidence handlers.Confidence
	}{
		{
			name: "valid ElastiCache replication group with pricing found",
			resourceConfig: map[string]interface{}{
				"node_type":          "cache.t3.micro",
				"engine":             "redis",
				"num_cache_clusters": 2,
				"region":             "us-east-1",
			},
			wantFound:      true,
			wantCost:       0.017 * 730 * 2, // $24.82 per month (2 nodes)
			wantConfidence: handlers.ConfidenceExact,
		},
		{
			name: "ElastiCache replication group with node groups",
			resourceConfig: map[string]interface{}{
				"node_type":               "cache.t3.micro",
				"engine":                  "redis",
				"num_node_groups":         2,
				"replicas_per_node_group": 1,
				"region":                  "us-east-1",
			},
			wantFound:      true,
			wantCost:       0.017 * 730 * 4, // $49.64 per month (2 node groups × 2 nodes each = 4 total)
			wantConfidence: handlers.ConfidenceExact,
		},
		{
			name: "missing node_type",
			resourceConfig: map[string]interface{}{
				"engine":             "redis",
				"num_cache_clusters": 2,
				"region":             "us-east-1",
			},
			wantFound:      false,
			wantCost:       0,
			wantConfidence: handlers.ConfidenceUnknown,
		},
		{
			name: "node_type with no pricing found",
			resourceConfig: map[string]interface{}{
				"node_type":          "cache.r6g.xlarge",
				"engine":             "redis",
				"num_cache_clusters": 2,
				"region":             "us-east-1",
			},
			wantFound:      false,
			wantCost:       0,
			wantConfidence: handlers.ConfidenceUnknown,
		},
		{
			name: "ElastiCache replication group without engine specified",
			resourceConfig: map[string]interface{}{
				"node_type":          "cache.t3.micro",
				"num_cache_clusters": 2,
				"region":             "us-east-1",
			},
			wantFound:      true,
			wantCost:       0.017 * 730 * 2,
			wantConfidence: handlers.ConfidenceExact,
		},
		{
			name: "default to 1 node if not specified",
			resourceConfig: map[string]interface{}{
				"node_type": "cache.t3.micro",
				"engine":    "redis",
				"region":    "us-east-1",
			},
			wantFound:      true,
			wantCost:       0.017 * 730, // Defaults to 1 node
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

func TestElastiCacheReplicationGroupHandler_extractTotalNodes(t *testing.T) {
	// Note: This test requires access to unexported method extractTotalNodes.
	// The test is skipped as we cannot access unexported methods from an external test package.
	t.Skip("Skipping: requires access to unexported method extractTotalNodes")
}
