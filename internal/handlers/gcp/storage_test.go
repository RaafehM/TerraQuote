package gcp

import (
	"context"
	"testing"

	"github.com/raafeh/terraquote/internal/handlers"
	"github.com/raafeh/terraquote/internal/pricing/cache"
	"github.com/raafeh/terraquote/internal/pricing/lookup"
)

func TestNewStorageHandler(t *testing.T) {
	handler := NewStorageHandler()

	if handler == nil {
		t.Fatal("NewStorageHandler() returned nil")
	}

	if handler.ResourceType() != "google_storage_bucket" {
		t.Errorf("ResourceType() = %v, want google_storage_bucket", handler.ResourceType())
	}
}

func TestStorageHandler_EstimateCost(t *testing.T) {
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

	handler := NewStorageHandler()

	tests := []struct {
		name           string
		resourceConfig map[string]interface{}
		wantConfidence handlers.Confidence
	}{
		{
			name: "Storage bucket with location",
			resourceConfig: map[string]interface{}{
				"location": "us-central1",
			},
			wantConfidence: handlers.ConfidenceUnknown,
		},
		{
			name: "Storage bucket with storage class",
			resourceConfig: map[string]interface{}{
				"location":      "us-central1",
				"storage_class": "NEARLINE",
			},
			wantConfidence: handlers.ConfidenceUnknown,
		},
		{
			name:           "Storage bucket without location",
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

			// GCP Storage costs are 0 in MVP (requires usage-based modeling).
			if estimate.Cost != 0 {
				t.Errorf("EstimateCost() Cost = %v, want 0 (MVP placeholder)", estimate.Cost)
			}
		})
	}
}

func TestStorageHandler_extractStorageClass(t *testing.T) {
	handler := NewStorageHandler()

	tests := []struct {
		name           string
		resourceConfig map[string]interface{}
		want           string
	}{
		{
			name: "default storage class",
			resourceConfig: map[string]interface{}{
				"location": "us-central1",
			},
			want: "STANDARD",
		},
		{
			name: "STANDARD storage class",
			resourceConfig: map[string]interface{}{
				"storage_class": "STANDARD",
			},
			want: "STANDARD",
		},
		{
			name: "NEARLINE storage class",
			resourceConfig: map[string]interface{}{
				"storage_class": "NEARLINE",
			},
			want: "NEARLINE",
		},
		{
			name: "lowercase storage class",
			resourceConfig: map[string]interface{}{
				"storage_class": "coldline",
			},
			want: "COLDLINE",
		},
		{
			name: "storage class from lifecycle rule",
			resourceConfig: map[string]interface{}{
				"lifecycle_rule": []interface{}{
					map[string]interface{}{
						"action": []interface{}{
							map[string]interface{}{
								"storage_class": "ARCHIVE",
							},
						},
					},
				},
			},
			want: "ARCHIVE",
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
