package aws

import (
	"context"
	"testing"

	"github.com/raafeh/terraquote/internal/handlers"
	"github.com/raafeh/terraquote/internal/pricing"
	"github.com/raafeh/terraquote/internal/pricing/cache"
	"github.com/raafeh/terraquote/internal/pricing/lookup"
)

func TestNewRDSHandler(t *testing.T) {
	handler := NewRDSHandler()

	if handler == nil {
		t.Fatal("NewRDSHandler() returned nil")
	}

	if handler.ResourceType() != "aws_db_instance" {
		t.Errorf("ResourceType() = %v, want aws_db_instance", handler.ResourceType())
	}

	// Test UsageCostKeys
	keys := handler.UsageCostKeys()
	expectedKeys := []string{"io_requests", "backup_storage_gb"}
	if len(keys) != len(expectedKeys) {
		t.Errorf("UsageCostKeys() length = %v, want %v", len(keys), len(expectedKeys))
	}

	for i, key := range keys {
		if key != expectedKeys[i] {
			t.Errorf("UsageCostKeys()[%d] = %v, want %v", i, key, expectedKeys[i])
		}
	}
}

func TestRDSHandler_EstimateCost(t *testing.T) {
	ctx := context.Background()

	// Create test database and lookup engine.
	db, err := cache.NewDB(cache.Config{})
	if err != nil {
		t.Fatalf("failed to create test database: %v", err)
	}

	// Insert test pricing data.
	testPrice := pricing.Price{
		Provider: "aws",
		Service:  "rds",
		SKU:      "db.t3.micro",
		Region:   "us-east-1",
		Amount:   0.017, // $0.017 per hour
		Unit:     "Hrs",
	}
	if err := db.InsertPricingEntry(testPrice); err != nil {
		t.Fatalf("failed to insert test price: %v", err)
	}

	lookupEngine, err := lookup.NewEngine(lookup.Config{DB: db})
	if err != nil {
		t.Fatalf("failed to create lookup engine: %v", err)
	}

	handler := NewRDSHandler()

	tests := []struct {
		name           string
		resourceConfig map[string]interface{}
		wantFound      bool
		wantCost       float64
		wantConfidence handlers.Confidence
	}{
		{
			name: "valid RDS instance with pricing found",
			resourceConfig: map[string]interface{}{
				"instance_class": "db.t3.micro",
				"engine":         "mysql",
				"region":         "us-east-1",
			},
			wantFound:      true,
			wantCost:       0.017 * 730, // $12.41 per month
			wantConfidence: handlers.ConfidenceExact,
		},
		{
			name: "missing instance_class",
			resourceConfig: map[string]interface{}{
				"engine": "mysql",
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
				"engine":         "mysql",
				"region":         "us-east-1",
			},
			wantFound:      false,
			wantCost:       0,
			wantConfidence: handlers.ConfidenceUnknown,
		},
		{
			name: "RDS without engine specified",
			resourceConfig: map[string]interface{}{
				"instance_class": "db.t3.micro",
				"region":         "us-east-1",
			},
			wantFound:      true,
			wantCost:       0.017 * 730,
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

func TestRDSHandler_extractEngine(t *testing.T) {
	handler := NewRDSHandler()

	tests := []struct {
		name           string
		resourceConfig map[string]interface{}
		want           string
	}{
		{
			name: "engine from engine attribute",
			resourceConfig: map[string]interface{}{
				"engine": "mysql",
			},
			want: "mysql",
		},
		{
			name: "engine from engine_version (mysql)",
			resourceConfig: map[string]interface{}{
				"engine_version": "5.7.mysql_aurora.2.07.2",
			},
			want: "mysql",
		},
		{
			name: "engine from engine_version (postgres)",
			resourceConfig: map[string]interface{}{
				"engine_version": "13.4.postgres",
			},
			want: "postgres",
		},
		{
			name: "no engine specified",
			resourceConfig: map[string]interface{}{
				"instance_class": "db.t3.micro",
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

func TestRDSHandler_extractRegion(t *testing.T) {
	handler := NewRDSHandler()

	tests := []struct {
		name           string
		resourceConfig map[string]interface{}
		wantRegion     string
	}{
		{
			name: "region from direct attribute",
			resourceConfig: map[string]interface{}{
				"region": "us-east-1",
			},
			wantRegion: "us-east-1",
		},
		{
			name: "region from availability zone",
			resourceConfig: map[string]interface{}{
				"availability_zone": "us-east-1a",
			},
			wantRegion: "us-east-1",
		},
		{
			name: "region from provider config",
			resourceConfig: map[string]interface{}{
				"provider": map[string]interface{}{
					"region": "us-west-2",
				},
			},
			wantRegion: "us-west-2",
		},
		{
			name: "region from direct attribute takes precedence",
			resourceConfig: map[string]interface{}{
				"region":            "us-east-1",
				"availability_zone": "us-west-2a",
			},
			wantRegion: "us-east-1",
		},
		{
			name: "missing region",
			resourceConfig: map[string]interface{}{
				"instance_class": "db.t3.micro",
			},
			wantRegion: "",
		},
		{
			name: "region normalization",
			resourceConfig: map[string]interface{}{
				"region": "US-EAST-1",
			},
			wantRegion: "us-east-1",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := handler.extractRegion(tt.resourceConfig)
			if got != tt.wantRegion {
				t.Errorf("extractRegion() = %v, want %v", got, tt.wantRegion)
			}
		})
	}
}

func TestRDSHandler_EstimateCost_EdgeCases(t *testing.T) {
	ctx := context.Background()

	// Create test database and lookup engine.
	db, err := cache.NewDB(cache.Config{})
	if err != nil {
		t.Fatalf("failed to create test database: %v", err)
	}

	// Insert test pricing data for instance class only (no engine).
	testPrice := pricing.Price{
		Provider: "aws",
		Service:  "rds",
		SKU:      "db.t3.small",
		Region:   "us-east-1",
		Amount:   0.034, // $0.034 per hour
		Unit:     "Hrs",
	}
	if err := db.InsertPricingEntry(testPrice); err != nil {
		t.Fatalf("failed to insert test price: %v", err)
	}

	lookupEngine, err := lookup.NewEngine(lookup.Config{DB: db})
	if err != nil {
		t.Fatalf("failed to create lookup engine: %v", err)
	}

	handler := NewRDSHandler()

	tests := []struct {
		name           string
		resourceConfig map[string]interface{}
		wantFound      bool
		wantConfidence handlers.Confidence
	}{
		{
			name: "RDS with engine in SKU, fallback to instance class only",
			resourceConfig: map[string]interface{}{
				"instance_class": "db.t3.small",
				"engine":         "postgres",
				"region":         "us-east-1",
			},
			wantFound:      true,
			wantConfidence: handlers.ConfidenceExact,
		},
		{
			name: "missing region defaults to us-east-1",
			resourceConfig: map[string]interface{}{
				"instance_class": "db.t3.small",
			},
			wantFound:      true,
			wantConfidence: handlers.ConfidenceExact,
		},
		{
			name: "empty instance_class",
			resourceConfig: map[string]interface{}{
				"instance_class": "",
				"region":         "us-east-1",
			},
			wantFound:      false,
			wantConfidence: handlers.ConfidenceUnknown,
		},
		{
			name: "region from availability zone",
			resourceConfig: map[string]interface{}{
				"instance_class":    "db.t3.small",
				"availability_zone": "us-east-1a",
			},
			wantFound:      true,
			wantConfidence: handlers.ConfidenceExact,
		},
		{
			name: "region from provider config",
			resourceConfig: map[string]interface{}{
				"instance_class": "db.t3.small",
				"provider": map[string]interface{}{
					"region": "us-east-1",
				},
			},
			wantFound:      true,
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

			if estimate.Confidence != tt.wantConfidence {
				t.Errorf("EstimateCost() Confidence = %v, want %v", estimate.Confidence, tt.wantConfidence)
			}
		})
	}
}
