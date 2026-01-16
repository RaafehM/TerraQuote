package aws

import (
	"context"
	"testing"

	"github.com/raafeh/terraquote/internal/handlers"
	"github.com/raafeh/terraquote/internal/pricing/cache"
	"github.com/raafeh/terraquote/internal/pricing/lookup"
)

func TestNewLambdaHandler(t *testing.T) {
	handler := NewLambdaHandler()

	if handler == nil {
		t.Fatal("NewLambdaHandler() returned nil")
	}

	if handler.ResourceType() != "aws_lambda_function" {
		t.Errorf("ResourceType() = %v, want aws_lambda_function", handler.ResourceType())
	}

	keys := handler.UsageKeys()
	expectedKeys := []string{"memory_size", "region"}
	if len(keys) != len(expectedKeys) {
		t.Errorf("UsageKeys() length = %v, want %v", len(keys), len(expectedKeys))
	}

	// Test UsageCostKeys
	usageCostKeys := handler.UsageCostKeys()
	expectedUsageCostKeys := []string{"invocations", "duration_gb_seconds"}
	if len(usageCostKeys) != len(expectedUsageCostKeys) {
		t.Errorf("UsageCostKeys() length = %v, want %v", len(usageCostKeys), len(expectedUsageCostKeys))
	}

	for i, key := range usageCostKeys {
		if key != expectedUsageCostKeys[i] {
			t.Errorf("UsageCostKeys()[%d] = %v, want %v", i, key, expectedUsageCostKeys[i])
		}
	}
}

func TestLambdaHandler_EstimateCost(t *testing.T) {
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

	handler := NewLambdaHandler()

	tests := []struct {
		name           string
		resourceConfig map[string]interface{}
		wantFound      bool
		wantCost       float64
		wantConfidence handlers.Confidence
	}{
		{
			name: "valid Lambda function with memory size",
			resourceConfig: map[string]interface{}{
				"memory_size": 256,
				"region":      "us-east-1",
			},
			wantFound:      true, // Will use estimate when pricing not found
			wantCost:       0.0,  // Will be calculated by estimateBaseCost
			wantConfidence: handlers.ConfidenceEstimate,
		},
		{
			name: "missing memory size defaults to 128MB",
			resourceConfig: map[string]interface{}{
				"region": "us-east-1",
			},
			wantFound:      true,
			wantCost:       0.0, // Will be calculated
			wantConfidence: handlers.ConfidenceEstimate,
		},
		{
			name: "memory size as string",
			resourceConfig: map[string]interface{}{
				"memory_size": "512",
				"region":      "us-east-1",
			},
			wantFound:      true,
			wantCost:       0.0,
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

			if (estimate.Cost > 0) != tt.wantFound {
				t.Errorf("EstimateCost() found = %v, want %v", estimate.Cost > 0, tt.wantFound)
			}

			if tt.wantFound {
				// For Lambda, we expect a cost estimate even when pricing not found.
				if estimate.Cost <= 0 {
					t.Errorf("EstimateCost() Cost = %v, want > 0", estimate.Cost)
				}

				if estimate.Confidence != tt.wantConfidence {
					t.Errorf("EstimateCost() Confidence = %v, want %v", estimate.Confidence, tt.wantConfidence)
				}
			}
		})
	}
}

func TestLambdaHandler_extractMemorySize(t *testing.T) {
	handler := NewLambdaHandler()

	tests := []struct {
		name           string
		resourceConfig map[string]interface{}
		want           int
		wantOk         bool
	}{
		{
			name: "memory size as integer",
			resourceConfig: map[string]interface{}{
				"memory_size": 256,
			},
			want:   256,
			wantOk: true,
		},
		{
			name: "memory size as string",
			resourceConfig: map[string]interface{}{
				"memory_size": "512",
			},
			want:   512,
			wantOk: true,
		},
		{
			name: "memory size as float64",
			resourceConfig: map[string]interface{}{
				"memory_size": 128.0,
			},
			want:   128,
			wantOk: true,
		},
		{
			name: "missing memory size",
			resourceConfig: map[string]interface{}{
				"region": "us-east-1",
			},
			want:   0,
			wantOk: false,
		},
		{
			name: "invalid memory size (zero)",
			resourceConfig: map[string]interface{}{
				"memory_size": 0,
			},
			want:   0,
			wantOk: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, ok := handler.extractMemorySize(tt.resourceConfig)
			if ok != tt.wantOk {
				t.Errorf("extractMemorySize() ok = %v, want %v", ok, tt.wantOk)
			}
			if got != tt.want {
				t.Errorf("extractMemorySize() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestLambdaHandler_extractRegion(t *testing.T) {
	handler := NewLambdaHandler()

	tests := []struct {
		name           string
		resourceConfig map[string]interface{}
		want           string
	}{
		{
			name: "region from region attribute",
			resourceConfig: map[string]interface{}{
				"region": "us-east-1",
			},
			want: "us-east-1",
		},
		{
			name: "region from provider config",
			resourceConfig: map[string]interface{}{
				"provider": map[string]interface{}{
					"region": "eu-west-1",
				},
			},
			want: "eu-west-1",
		},
		{
			name: "no region specified",
			resourceConfig: map[string]interface{}{
				"memory_size": 256,
			},
			want: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := handler.extractRegion(tt.resourceConfig)
			if got != tt.want {
				t.Errorf("extractRegion() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestLambdaHandler_calculateMonthlyCost(t *testing.T) {
	handler := NewLambdaHandler()

	tests := []struct {
		name         string
		amount       float64
		unit         string
		memorySizeMB int
		want         float64
		description  string
	}{
		{
			name:         "per GB-second pricing",
			amount:       0.0000166667,
			unit:         "GB-Second",
			memorySizeMB: 128,
			want:         0.0000166667 * (128.0 / 1024.0) * 2592000, // ~$5.40
			description:  "Standard Lambda pricing per GB-second",
		},
		{
			name:         "per GB-month pricing",
			amount:       0.20,
			unit:         "GB-Mo",
			memorySizeMB: 256,
			want:         0.20 * (256.0 / 1024.0), // $0.05
			description:  "Lambda pricing per GB-month",
		},
		{
			name:         "unknown unit defaults to per GB-second",
			amount:       0.0000166667,
			unit:         "Unknown",
			memorySizeMB: 128,
			want:         0.0000166667 * (128.0 / 1024.0) * 2592000,
			description:  "Unknown unit defaults to per GB-second",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := handler.calculateMonthlyCost(tt.amount, tt.unit, tt.memorySizeMB)
			// Allow small floating point differences.
			if got < tt.want*0.99 || got > tt.want*1.01 {
				t.Errorf("calculateMonthlyCost(%v, %v, %v) = %v, want approximately %v", tt.amount, tt.unit, tt.memorySizeMB, got, tt.want)
			}
		})
	}
}

func TestLambdaHandler_estimateBaseCost(t *testing.T) {
	handler := NewLambdaHandler()

	tests := []struct {
		name         string
		memorySizeMB int
		want         float64
		description  string
	}{
		{
			name:         "128MB memory",
			memorySizeMB: 128,
			want:         0.0000166667 * (128.0 / 1024.0) * 2592000, // ~$5.40
			description:  "Base cost for 128MB Lambda function",
		},
		{
			name:         "256MB memory",
			memorySizeMB: 256,
			want:         0.0000166667 * (256.0 / 1024.0) * 2592000, // ~$10.80
			description:  "Base cost for 256MB Lambda function",
		},
		{
			name:         "512MB memory",
			memorySizeMB: 512,
			want:         0.0000166667 * (512.0 / 1024.0) * 2592000, // ~$21.60
			description:  "Base cost for 512MB Lambda function",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := handler.estimateBaseCost(tt.memorySizeMB)
			// Allow small floating point differences.
			if got < tt.want*0.99 || got > tt.want*1.01 {
				t.Errorf("estimateBaseCost(%v) = %v, want approximately %v", tt.memorySizeMB, got, tt.want)
			}
		})
	}
}
