package aws

import (
	"context"
	"testing"

	"github.com/raafeh/terraquote/internal/handlers"
	"github.com/raafeh/terraquote/internal/pricing"
	"github.com/raafeh/terraquote/internal/pricing/cache"
	"github.com/raafeh/terraquote/internal/pricing/lookup"
)

func TestNewElastiCacheHandler(t *testing.T) {
	handler := NewElastiCacheHandler()

	if handler == nil {
		t.Fatal("NewElastiCacheHandler() returned nil")
	}

	if handler.ResourceType() != "aws_elasticache_cluster" {
		t.Errorf("ResourceType() = %v, want aws_elasticache_cluster", handler.ResourceType())
	}

	keys := handler.UsageKeys()
	expectedKeys := []string{"node_type", "engine", "region"}
	if len(keys) != len(expectedKeys) {
		t.Errorf("UsageKeys() length = %v, want %v", len(keys), len(expectedKeys))
	}

	usageCostKeys := handler.UsageCostKeys()
	expectedUsageCostKeys := []string{"data_transfer_gb"}
	if len(usageCostKeys) != len(expectedUsageCostKeys) {
		t.Errorf("UsageCostKeys() length = %v, want %v", len(usageCostKeys), len(expectedUsageCostKeys))
	}
}

func TestElastiCacheHandler_EstimateCost(t *testing.T) {
	ctx := context.Background()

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

	handler := NewElastiCacheHandler()

	tests := []struct {
		name           string
		resourceConfig map[string]interface{}
		wantFound      bool
		wantCost       float64
		wantConfidence handlers.Confidence
	}{
		{
			name: "valid ElastiCache cluster with pricing found",
			resourceConfig: map[string]interface{}{
				"node_type": "cache.t3.micro",
				"engine":    "redis",
				"region":    "us-east-1",
			},
			wantFound:      true,
			wantCost:       0.017 * 730, // $12.41 per month (1 node)
			wantConfidence: handlers.ConfidenceExact,
		},
		{
			name: "ElastiCache cluster with multiple nodes",
			resourceConfig: map[string]interface{}{
				"node_type":       "cache.t3.micro",
				"engine":          "redis",
				"num_cache_nodes": 3,
				"region":          "us-east-1",
			},
			wantFound:      true,
			wantCost:       0.017 * 730 * 3, // $37.23 per month (3 nodes)
			wantConfidence: handlers.ConfidenceExact,
		},
		{
			name: "missing node_type",
			resourceConfig: map[string]interface{}{
				"engine": "redis",
				"region": "us-east-1",
			},
			wantFound:      false,
			wantCost:       0,
			wantConfidence: handlers.ConfidenceUnknown,
		},
		{
			name: "node_type with no pricing found",
			resourceConfig: map[string]interface{}{
				"node_type": "cache.r6g.xlarge",
				"engine":    "redis",
				"region":    "us-east-1",
			},
			wantFound:      false,
			wantCost:       0,
			wantConfidence: handlers.ConfidenceUnknown,
		},
		{
			name: "ElastiCache without engine specified",
			resourceConfig: map[string]interface{}{
				"node_type": "cache.t3.micro",
				"region":    "us-east-1",
			},
			wantFound:      true,
			wantCost:       0.017 * 730,
			wantConfidence: handlers.ConfidenceExact,
		},
		{
			name: "memcached engine",
			resourceConfig: map[string]interface{}{
				"node_type": "cache.t3.micro",
				"engine":    "memcached",
				"region":    "us-east-1",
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

func TestElastiCacheHandler_extractEngine(t *testing.T) {
	handler := NewElastiCacheHandler()

	tests := []struct {
		name           string
		resourceConfig map[string]interface{}
		want           string
	}{
		{
			name: "engine from engine attribute",
			resourceConfig: map[string]interface{}{
				"engine": "redis",
			},
			want: "redis",
		},
		{
			name: "engine from engine_version (redis)",
			resourceConfig: map[string]interface{}{
				"engine_version": "6.2.redis",
			},
			want: "redis",
		},
		{
			name: "engine from engine_version (memcached)",
			resourceConfig: map[string]interface{}{
				"engine_version": "1.6.6.memcached",
			},
			want: "memcached",
		},
		{
			name: "no engine specified",
			resourceConfig: map[string]interface{}{
				"node_type": "cache.t3.micro",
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

func TestElastiCacheHandler_extractNumCacheNodes(t *testing.T) {
	handler := NewElastiCacheHandler()

	tests := []struct {
		name           string
		resourceConfig map[string]interface{}
		want           int
	}{
		{
			name: "num_cache_nodes as string",
			resourceConfig: map[string]interface{}{
				"num_cache_nodes": "3",
			},
			want: 3,
		},
		{
			name: "num_cache_nodes as integer",
			resourceConfig: map[string]interface{}{
				"num_cache_nodes": 3,
			},
			want: 3,
		},
		{
			name: "num_cache_nodes as float64",
			resourceConfig: map[string]interface{}{
				"num_cache_nodes": 3.0,
			},
			want: 3,
		},
		{
			name: "missing num_cache_nodes",
			resourceConfig: map[string]interface{}{
				"node_type": "cache.t3.micro",
			},
			want: 0,
		},
		{
			name: "invalid num_cache_nodes (zero)",
			resourceConfig: map[string]interface{}{
				"num_cache_nodes": 0,
			},
			want: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := handler.extractNumCacheNodes(tt.resourceConfig)
			if got != tt.want {
				t.Errorf("extractNumCacheNodes() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestElastiCacheHandler_extractRegion(t *testing.T) {
	handler := NewElastiCacheHandler()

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
				"node_type": "cache.t3.micro",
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
