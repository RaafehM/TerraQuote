package aws

import (
	"context"
	"testing"

	"github.com/raafeh/terraquote/internal/handlers"
	"github.com/raafeh/terraquote/internal/pricing"
	"github.com/raafeh/terraquote/internal/pricing/cache"
	"github.com/raafeh/terraquote/internal/pricing/lookup"
)

func TestNewRDSClusterHandler(t *testing.T) {
	handler := NewRDSClusterHandler()

	if handler == nil {
		t.Fatal("NewRDSClusterHandler() returned nil")
	}

	if handler.ResourceType() != "aws_rds_cluster" {
		t.Errorf("ResourceType() = %v, want aws_rds_cluster", handler.ResourceType())
	}

	keys := handler.UsageKeys()
	expectedKeys := []string{"engine", "instance_class", "region"}
	if len(keys) != len(expectedKeys) {
		t.Errorf("UsageKeys() length = %v, want %v", len(keys), len(expectedKeys))
	}

	usageCostKeys := handler.UsageCostKeys()
	expectedUsageCostKeys := []string{"io_requests", "backup_storage_gb"}
	if len(usageCostKeys) != len(expectedUsageCostKeys) {
		t.Errorf("UsageCostKeys() length = %v, want %v", len(usageCostKeys), len(expectedUsageCostKeys))
	}
}

func TestRDSClusterHandler_EstimateCost(t *testing.T) {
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

	// Insert storage pricing.
	storagePrice := pricing.Price{
		Provider: "aws",
		Service:  "rds",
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

	handler := NewRDSClusterHandler()

	tests := []struct {
		name           string
		resourceConfig map[string]interface{}
		wantFound      bool
		wantCost       float64
		wantConfidence handlers.Confidence
	}{
		{
			name: "valid RDS cluster with pricing found",
			resourceConfig: map[string]interface{}{
				"engine":         "aurora-mysql",
				"instance_class": "db.r6g.large",
				"region":         "us-east-1",
			},
			wantFound:      true,
			wantCost:       0.26 * 730, // $189.80 per month (1 instance)
			wantConfidence: handlers.ConfidenceExact,
		},
		{
			name: "RDS cluster with multiple instances",
			resourceConfig: map[string]interface{}{
				"engine":         "aurora-mysql",
				"instance_class": "db.r6g.large",
				"instance_count": "3",
				"region":         "us-east-1",
			},
			wantFound:      true,
			wantCost:       0.26 * 730 * 3, // $569.40 per month (3 instances)
			wantConfidence: handlers.ConfidenceExact,
		},
		{
			name: "RDS cluster with storage",
			resourceConfig: map[string]interface{}{
				"engine":            "aurora-mysql",
				"instance_class":    "db.r6g.large",
				"allocated_storage": 100,
				"region":            "us-east-1",
			},
			wantFound:      true,
			wantCost:       0.26*730 + 0.10*100, // Instance cost + storage cost
			wantConfidence: handlers.ConfidenceExact,
		},
		{
			name: "missing engine",
			resourceConfig: map[string]interface{}{
				"instance_class": "db.r6g.large",
				"region":         "us-east-1",
			},
			wantFound:      false,
			wantCost:       0,
			wantConfidence: handlers.ConfidenceUnknown,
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
				"engine":         "aurora-mysql",
				"instance_class": "db.t3.xlarge",
				"region":         "us-east-1",
			},
			wantFound:      false,
			wantCost:       0,
			wantConfidence: handlers.ConfidenceUnknown,
		},
		{
			name: "aurora-postgresql engine",
			resourceConfig: map[string]interface{}{
				"engine":         "aurora-postgresql",
				"instance_class": "db.r6g.large",
				"region":         "us-east-1",
			},
			wantFound:      true,
			wantCost:       0.26 * 730, // Should normalize to aurora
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

func TestRDSClusterHandler_extractEngine(t *testing.T) {
	handler := NewRDSClusterHandler()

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

func TestRDSClusterHandler_extractInstanceClassAndCount(t *testing.T) {
	handler := NewRDSClusterHandler()

	tests := []struct {
		name           string
		resourceConfig map[string]interface{}
		wantClass      string
		wantCount      int
	}{
		{
			name: "instance_class from instance_class attribute",
			resourceConfig: map[string]interface{}{
				"instance_class": "db.r6g.large",
			},
			wantClass: "db.r6g.large",
			wantCount: 1,
		},
		{
			name: "instance_class with instance_count",
			resourceConfig: map[string]interface{}{
				"instance_class": "db.r6g.large",
				"instance_count": "3",
			},
			wantClass: "db.r6g.large",
			wantCount: 3,
		},
		{
			name: "instance_class from cluster_instance_class",
			resourceConfig: map[string]interface{}{
				"cluster_instance_class": "db.r6g.large",
			},
			wantClass: "db.r6g.large",
			wantCount: 1,
		},
		{
			name: "instance_class from cluster_instances",
			resourceConfig: map[string]interface{}{
				"cluster_instances": []interface{}{
					map[string]interface{}{
						"instance_class": "db.r6g.large",
					},
					map[string]interface{}{
						"instance_class": "db.r6g.large",
					},
				},
			},
			wantClass: "db.r6g.large",
			wantCount: 2,
		},
		{
			name: "missing instance_class",
			resourceConfig: map[string]interface{}{
				"engine": "aurora-mysql",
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

func TestRDSClusterHandler_normalizeAuroraEngine(t *testing.T) {
	handler := NewRDSClusterHandler()

	tests := []struct {
		name   string
		engine string
		want   string
	}{
		{
			name:   "aurora-mysql",
			engine: "aurora-mysql",
			want:   "aurora",
		},
		{
			name:   "aurora-postgresql",
			engine: "aurora-postgresql",
			want:   "aurora",
		},
		{
			name:   "aurora",
			engine: "aurora",
			want:   "aurora",
		},
		{
			name:   "mysql",
			engine: "mysql",
			want:   "mysql",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := handler.normalizeAuroraEngine(tt.engine)
			if got != tt.want {
				t.Errorf("normalizeAuroraEngine() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestRDSClusterHandler_extractRegion(t *testing.T) {
	handler := NewRDSClusterHandler()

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
			name: "region from availability_zones",
			resourceConfig: map[string]interface{}{
				"availability_zones": []interface{}{"us-east-1a"},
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
			name: "missing region",
			resourceConfig: map[string]interface{}{
				"engine": "aurora-mysql",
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
