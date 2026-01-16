package aws

import (
	"context"
	"testing"

	"github.com/raafeh/terraquote/internal/handlers"
	"github.com/raafeh/terraquote/internal/pricing"
	"github.com/raafeh/terraquote/internal/pricing/cache"
	"github.com/raafeh/terraquote/internal/pricing/lookup"
)

func TestNewDocumentDBHandler(t *testing.T) {
	handler := NewDocumentDBHandler()

	if handler == nil {
		t.Fatal("NewDocumentDBHandler() returned nil")
	}

	if handler.ResourceType() != "aws_docdb_cluster" {
		t.Errorf("ResourceType() = %v, want aws_docdb_cluster", handler.ResourceType())
	}

	keys := handler.UsageKeys()
	expectedKeys := []string{"instance_class", "region"}
	if len(keys) != len(expectedKeys) {
		t.Errorf("UsageKeys() length = %v, want %v", len(keys), len(expectedKeys))
	}

	usageCostKeys := handler.UsageCostKeys()
	expectedUsageCostKeys := []string{"io_requests", "backup_storage_gb"}
	if len(usageCostKeys) != len(expectedUsageCostKeys) {
		t.Errorf("UsageCostKeys() length = %v, want %v", len(usageCostKeys), len(expectedUsageCostKeys))
	}
}

func TestDocumentDBHandler_EstimateCost(t *testing.T) {
	ctx := context.Background()

	// Create test database and lookup engine.
	db, err := cache.NewDB(cache.Config{})
	if err != nil {
		t.Fatalf("failed to create test database: %v", err)
	}

	// Insert test pricing data for DocumentDB.
	testPrice := pricing.Price{
		Provider: "aws",
		Service:  "docdb",
		SKU:      "db.r5.large",
		Region:   "us-east-1",
		Amount:   0.277, // $0.277 per hour
		Unit:     "Hrs",
	}
	if err := db.InsertPricingEntry(testPrice); err != nil {
		t.Fatalf("failed to insert test price: %v", err)
	}

	// Insert storage pricing.
	storagePrice := pricing.Price{
		Provider: "aws",
		Service:  "docdb",
		SKU:      "storage",
		Region:   "us-east-1",
		Amount:   0.10, // $0.10 per GB-month
		Unit:     "GB-Mo",
	}
	if err := db.InsertPricingEntry(storagePrice); err != nil {
		t.Fatalf("failed to insert storage price: %v", err)
	}

	lookupEngine, err := lookup.NewEngine(lookup.Config{DB: db})
	if err != nil {
		t.Fatalf("failed to create lookup engine: %v", err)
	}

	handler := NewDocumentDBHandler()

	tests := []struct {
		name           string
		resourceConfig map[string]interface{}
		wantFound      bool
		wantCost       float64
		wantConfidence handlers.Confidence
	}{
		{
			name: "valid DocumentDB cluster with pricing found",
			resourceConfig: map[string]interface{}{
				"instance_class": "db.r5.large",
				"region":         "us-east-1",
			},
			wantFound:      true,
			wantCost:       0.277 * 730, // $202.21 per month (1 instance)
			wantConfidence: handlers.ConfidenceExact,
		},
		{
			name: "DocumentDB cluster with multiple instances",
			resourceConfig: map[string]interface{}{
				"instance_class": "db.r5.large",
				"instance_count": "3",
				"region":         "us-east-1",
			},
			wantFound:      true,
			wantCost:       0.277 * 730 * 3, // $606.63 per month (3 instances)
			wantConfidence: handlers.ConfidenceExact,
		},
		{
			name: "DocumentDB cluster with storage",
			resourceConfig: map[string]interface{}{
				"instance_class":    "db.r5.large",
				"allocated_storage": 100,
				"region":            "us-east-1",
			},
			wantFound:      true,
			wantCost:       0.277*730 + 0.10*100, // Instance cost + storage cost
			wantConfidence: handlers.ConfidenceExact,
		},
		{
			name: "missing instance_class",
			resourceConfig: map[string]interface{}{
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
				"region":         "us-east-1",
			},
			wantFound:      false,
			wantCost:       0,
			wantConfidence: handlers.ConfidenceUnknown,
		},
		{
			name: "instance_class from cluster_instance_class",
			resourceConfig: map[string]interface{}{
				"cluster_instance_class": "db.r5.large",
				"region":                 "us-east-1",
			},
			wantFound:      true,
			wantCost:       0.277 * 730,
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

func TestDocumentDBHandler_extractInstanceClassAndCount(t *testing.T) {
	handler := NewDocumentDBHandler()

	tests := []struct {
		name           string
		resourceConfig map[string]interface{}
		wantClass      string
		wantCount      int
	}{
		{
			name: "instance_class from instance_class attribute",
			resourceConfig: map[string]interface{}{
				"instance_class": "db.r5.large",
			},
			wantClass: "db.r5.large",
			wantCount: 1,
		},
		{
			name: "instance_class with instance_count",
			resourceConfig: map[string]interface{}{
				"instance_class": "db.r5.large",
				"instance_count": "3",
			},
			wantClass: "db.r5.large",
			wantCount: 3,
		},
		{
			name: "instance_class from cluster_instance_class",
			resourceConfig: map[string]interface{}{
				"cluster_instance_class": "db.r5.large",
			},
			wantClass: "db.r5.large",
			wantCount: 1,
		},
		{
			name: "instance_class from cluster_instances",
			resourceConfig: map[string]interface{}{
				"cluster_instances": []interface{}{
					map[string]interface{}{
						"instance_class": "db.r5.large",
					},
					map[string]interface{}{
						"instance_class": "db.r5.large",
					},
				},
			},
			wantClass: "db.r5.large",
			wantCount: 2,
		},
		{
			name: "missing instance_class",
			resourceConfig: map[string]interface{}{
				"region": "us-east-1",
			},
			wantClass: "",
			wantCount: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gotClass, gotCount := handler.extractInstanceClassAndCount(tt.resourceConfig)
			if gotClass != tt.wantClass {
				t.Errorf("extractInstanceClassAndCount() class = %v, want %v", gotClass, tt.wantClass)
			}
			if gotCount != tt.wantCount {
				t.Errorf("extractInstanceClassAndCount() count = %v, want %v", gotCount, tt.wantCount)
			}
		})
	}
}

func TestDocumentDBHandler_extractRegion(t *testing.T) {
	handler := NewDocumentDBHandler()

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
			name: "region from availability_zones array (first AZ)",
			resourceConfig: map[string]interface{}{
				"availability_zones": []interface{}{"us-east-1a", "us-east-1b"},
			},
			wantRegion: "us-east-1",
		},
		{
			name: "region from availability_zones with different format",
			resourceConfig: map[string]interface{}{
				"availability_zones": []interface{}{"ap-southeast-1a"},
			},
			wantRegion: "ap-southeast-1",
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
				"region":             "us-east-1",
				"availability_zones": []interface{}{"us-west-2a"},
			},
			wantRegion: "us-east-1",
		},
		{
			name: "missing region",
			resourceConfig: map[string]interface{}{
				"instance_class": "db.r5.large",
			},
			wantRegion: "",
		},
		{
			name: "empty availability_zones",
			resourceConfig: map[string]interface{}{
				"availability_zones": []interface{}{},
			},
			wantRegion: "",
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

func TestDocumentDBHandler_calculateStorageCost(t *testing.T) {
	ctx := context.Background()

	// Create test database and lookup engine.
	db, err := cache.NewDB(cache.Config{})
	if err != nil {
		t.Fatalf("failed to create test database: %v", err)
	}

	// Insert storage pricing.
	storagePrice := pricing.Price{
		Provider: "aws",
		Service:  "docdb",
		SKU:      "storage",
		Region:   "us-east-1",
		Amount:   0.10, // $0.10 per GB-month
		Unit:     "GB-Mo",
	}
	if err := db.InsertPricingEntry(storagePrice); err != nil {
		t.Fatalf("failed to insert storage price: %v", err)
	}

	lookupEngine, err := lookup.NewEngine(lookup.Config{DB: db})
	if err != nil {
		t.Fatalf("failed to create lookup engine: %v", err)
	}

	handler := NewDocumentDBHandler()

	tests := []struct {
		name           string
		resourceConfig map[string]interface{}
		wantCost       float64
	}{
		{
			name: "allocated_storage as string",
			resourceConfig: map[string]interface{}{
				"allocated_storage": "100",
			},
			wantCost: 0.10 * 100, // $10.00 per month
		},
		{
			name: "allocated_storage as int",
			resourceConfig: map[string]interface{}{
				"allocated_storage": 200,
			},
			wantCost: 0.10 * 200, // $20.00 per month
		},
		{
			name: "allocated_storage as float64",
			resourceConfig: map[string]interface{}{
				"allocated_storage": 150.0,
			},
			wantCost: 0.10 * 150, // $15.00 per month
		},
		{
			name: "missing allocated_storage",
			resourceConfig: map[string]interface{}{
				"instance_class": "db.r5.large",
			},
			wantCost: 0.0,
		},
		{
			name: "zero allocated_storage",
			resourceConfig: map[string]interface{}{
				"allocated_storage": 0,
			},
			wantCost: 0.0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := handler.calculateStorageCost(ctx, tt.resourceConfig, lookupEngine, "us-east-1")
			// Allow small floating point differences
			if got < tt.wantCost*0.999 || got > tt.wantCost*1.001 {
				t.Errorf("calculateStorageCost() = %v, want %v", got, tt.wantCost)
			}
		})
	}
}
