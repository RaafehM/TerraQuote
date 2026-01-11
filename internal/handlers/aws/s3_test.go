package aws

import (
	"context"
	"testing"

	"github.com/raafeh/terraquote/internal/handlers"
	"github.com/raafeh/terraquote/internal/pricing/cache"
	"github.com/raafeh/terraquote/internal/pricing/lookup"
)

func TestNewS3Handler(t *testing.T) {
	handler := NewS3Handler()

	if handler == nil {
		t.Fatal("NewS3Handler() returned nil")
	}

	if handler.ResourceType() != "aws_s3_bucket" {
		t.Errorf("ResourceType() = %v, want aws_s3_bucket", handler.ResourceType())
	}

	// Test UsageCostKeys
	keys := handler.UsageCostKeys()
	expectedKeys := []string{"storage_gb", "put_requests", "get_requests", "data_transfer_gb"}
	if len(keys) != len(expectedKeys) {
		t.Errorf("UsageCostKeys() length = %v, want %v", len(keys), len(expectedKeys))
	}

	for i, key := range keys {
		if key != expectedKeys[i] {
			t.Errorf("UsageCostKeys()[%d] = %v, want %v", i, key, expectedKeys[i])
		}
	}
}

func TestS3Handler_EstimateCost(t *testing.T) {
	ctx := context.Background()

	// Create test database and lookup engine.
	db, err := cache.NewDB(cache.Config{})
	if err != nil {
		t.Fatalf("failed to create test database: %v", err)
	}

	lookupEngine, err := lookup.NewEngine(lookup.Config{DB: db})
	if err != nil {
		t.Fatalf("failed to create lookup engine: %v", err)
	}

	handler := NewS3Handler()

	tests := []struct {
		name           string
		resourceConfig map[string]interface{}
		wantConfidence handlers.Confidence
	}{
		{
			name: "S3 bucket with region",
			resourceConfig: map[string]interface{}{
				"region": "us-east-1",
			},
			wantConfidence: handlers.ConfidenceUnknown,
		},
		{
			name:           "S3 bucket without region",
			resourceConfig: map[string]interface{}{},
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

			if estimate.Confidence != tt.wantConfidence {
				t.Errorf("EstimateCost() Confidence = %v, want %v", estimate.Confidence, tt.wantConfidence)
			}

			// S3 costs are 0 in MVP (requires usage-based modeling).
			if estimate.Cost != 0 {
				t.Errorf("EstimateCost() Cost = %v, want 0 (MVP placeholder)", estimate.Cost)
			}
		})
	}
}

func TestS3Handler_extractStorageClass(t *testing.T) {
	handler := NewS3Handler()

	tests := []struct {
		name           string
		resourceConfig map[string]interface{}
		want           string
	}{
		{
			name: "default storage class",
			resourceConfig: map[string]interface{}{
				"region": "us-east-1",
			},
			want: "STANDARD",
		},
		{
			name: "storage class from lifecycle rule",
			resourceConfig: map[string]interface{}{
				"lifecycle_rule": []interface{}{
					map[string]interface{}{
						"transition": []interface{}{
							map[string]interface{}{
								"storage_class": "GLACIER",
							},
						},
					},
				},
			},
			want: "GLACIER",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := handler.extractStorageClass(tt.resourceConfig)
			if got != tt.want {
				t.Errorf("extractStorageClass() = %v, want %v", got, tt.want)
			}
		})
	}
}
