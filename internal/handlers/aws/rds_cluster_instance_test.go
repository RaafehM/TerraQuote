package aws

import (
	"context"
	"testing"

	"github.com/raafeh/terraquote/internal/handlers"
	"github.com/raafeh/terraquote/internal/pricing"
	"github.com/raafeh/terraquote/internal/pricing/cache"
	"github.com/raafeh/terraquote/internal/pricing/lookup"
)

func TestNewRDSClusterInstanceHandler(t *testing.T) {
	handler := NewRDSClusterInstanceHandler()

	if handler == nil {
		t.Fatal("NewRDSClusterInstanceHandler() returned nil")
	}

	if handler.ResourceType() != "aws_rds_cluster_instance" {
		t.Errorf("ResourceType() = %v, want aws_rds_cluster_instance", handler.ResourceType())
	}

	keys := handler.UsageKeys()
	expectedKeys := []string{"instance_class", "engine", "region"}
	if len(keys) != len(expectedKeys) {
		t.Errorf("UsageKeys() length = %v, want %v", len(keys), len(expectedKeys))
	}

	usageCostKeys := handler.UsageCostKeys()
	expectedUsageCostKeys := []string{"io_requests", "backup_storage_gb"}
	if len(usageCostKeys) != len(expectedUsageCostKeys) {
		t.Errorf("UsageCostKeys() length = %v, want %v", len(usageCostKeys), len(expectedUsageCostKeys))
	}
}

func TestRDSClusterInstanceHandler_EstimateCost(t *testing.T) {
	ctx := context.Background()

	// Create test database and lookup engine.
	db, err := cache.NewDB(cache.Config{})
	if err != nil {
		t.Fatalf("failed to create test database: %v", err)
	}

	// Insert test pricing data for Aurora MySQL.
	testPrice := pricing.Price{
		Provider: "aws",
		Service:  "rds",
		SKU:      "db.r6g.large-aurora",
		Region:   "us-east-1",
		Amount:   0.26, // $0.26 per hour
		Unit:     "Hrs",
	}
	if err := db.InsertPricingEntry(testPrice); err != nil {
		t.Fatalf("failed to insert test price: %v", err)
	}

	// Insert test pricing data for RDS without engine (fallback).
	testPriceNoEngine := pricing.Price{
		Provider: "aws",
		Service:  "rds",
		SKU:      "db.r6g.large",
		Region:   "us-east-1",
		Amount:   0.26, // $0.26 per hour
		Unit:     "Hrs",
	}
	if err := db.InsertPricingEntry(testPriceNoEngine); err != nil {
		t.Fatalf("failed to insert test price (no engine): %v", err)
	}

	lookupEngine, err := lookup.NewEngine(lookup.Config{DB: db})
	if err != nil {
		t.Fatalf("failed to create lookup engine: %v", err)
	}

	handler := NewRDSClusterInstanceHandler()

	tests := []struct {
		name           string
		resourceConfig map[string]interface{}
		wantFound      bool
		wantCost       float64
		wantConfidence handlers.Confidence
	}{
		{
			name: "valid RDS cluster instance with pricing found",
			resourceConfig: map[string]interface{}{
				"instance_class": "db.r6g.large",
				"engine":         "aurora-mysql",
				"region":         "us-east-1",
			},
			wantFound:      true,
			wantCost:       0.26 * 730, // $189.80 per month
			wantConfidence: handlers.ConfidenceExact,
		},
		{
			name: "missing instance_class",
			resourceConfig: map[string]interface{}{
				"engine": "aurora-mysql",
				"region": "us-east-1",
			},
			wantFound:      false,
			wantCost:       0,
			wantConfidence: handlers.ConfidenceUnknown,
		},
		{
			name: "instance_class with no pricing found",
			resourceConfig: map[string]interface{}{
				"instance_class": "db.t3.xlarge",
				"engine":         "aurora-mysql",
				"region":         "us-east-1",
			},
			wantFound:      false,
			wantCost:       0,
			wantConfidence: handlers.ConfidenceUnknown,
		},
		{
			name: "RDS cluster instance without engine specified",
			resourceConfig: map[string]interface{}{
				"instance_class": "db.r6g.large",
				"region":         "us-east-1",
			},
			wantFound:      true,
			wantCost:       0.26 * 730,
			wantConfidence: handlers.ConfidenceExact,
		},
		{
			name: "aurora-postgresql engine",
			resourceConfig: map[string]interface{}{
				"instance_class": "db.r6g.large",
				"engine":         "aurora-postgresql",
				"region":         "us-east-1",
			},
			wantFound:      true,
			wantCost:       0.26 * 730, // Should normalize to aurora
			wantConfidence: handlers.ConfidenceExact,
		},
		{
			name: "region from availability_zone",
			resourceConfig: map[string]interface{}{
				"instance_class":    "db.r6g.large",
				"availability_zone": "us-east-1a",
			},
			wantFound:      true,
			wantCost:       0.26 * 730,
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

func TestRDSClusterInstanceHandler_extractEngine(t *testing.T) {
	handler := NewRDSClusterInstanceHandler()

	tests := []struct {
		name           string
		resourceConfig map[string]interface{}
		want           string
	}{
		{
			name: "engine from engine attribute",
			resourceConfig: map[string]interface{}{
				"engine": "aurora-mysql",
			},
			want: "aurora-mysql",
		},
		{
			name: "engine from engine_version (aurora-mysql)",
			resourceConfig: map[string]interface{}{
				"engine_version": "5.7.mysql_aurora.2.07.2",
			},
			want: "aurora-mysql",
		},
		{
			name: "engine from engine_version (aurora-postgresql)",
			resourceConfig: map[string]interface{}{
				"engine_version": "13.4.aurora-postgresql",
			},
			want: "aurora-postgresql",
		},
		{
			name: "no engine specified",
			resourceConfig: map[string]interface{}{
				"instance_class": "db.r6g.large",
			},
			want: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := handler.extractEngine(tt.resourceConfig)
			if got != tt.want {
				t.Errorf("extractEngine() = %v, want %v", got, tt.want)
			}
		})
	}
}
