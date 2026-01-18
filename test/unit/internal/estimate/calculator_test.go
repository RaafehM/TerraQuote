//go:build unit
// +build unit

package estimate_test

import (
	"context"
	"testing"

	"github.com/raafeh/terraquote/internal/estimate"
	"github.com/raafeh/terraquote/internal/handlers"
	"github.com/raafeh/terraquote/internal/handlers/aws"
	"github.com/raafeh/terraquote/internal/parser"
	"github.com/raafeh/terraquote/internal/pricing"
	"github.com/raafeh/terraquote/internal/pricing/cache"
	"github.com/raafeh/terraquote/internal/pricing/lookup"
)

func TestNewCalculator(t *testing.T) {
	registry := handlers.NewRegistry()
	db, _ := cache.NewDB(cache.Config{})
	lookupEngine, _ := lookup.NewEngine(lookup.Config{DB: db})

	tests := []struct {
		name    string
		config  estimate.Config
		wantErr bool
	}{
		{
			name: "valid config",
			config: estimate.Config{
				Registry:     registry,
				LookupEngine: lookupEngine,
			},
			wantErr: false,
		},
		{
			name: "missing registry",
			config: estimate.Config{
				Registry:     nil,
				LookupEngine: lookupEngine,
			},
			wantErr: true,
		},
		{
			name: "missing lookup engine",
			config: estimate.Config{
				Registry:     registry,
				LookupEngine: nil,
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			calc, err := estimate.NewCalculator(tt.config)
			if tt.wantErr {
				if err == nil {
					t.Error("expected error but got none")
				}
				return
			}

			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if calc == nil {
				t.Fatal("calculator is nil")
			}
		})
	}
}

func TestCalculator_Calculate(t *testing.T) {
	ctx := context.Background()

	// Create test database and lookup engine.
	db, err := cache.NewDB(cache.Config{})
	if err != nil {
		t.Fatalf("failed to create test database: %v", err)
	}

	// Insert test pricing data.
	testPrice := pricing.Price{
		Provider: "aws",
		Service:  "ec2",
		SKU:      "t3.micro",
		Region:   "us-east-1",
		Amount:   0.0104,
		Unit:     "Hrs",
	}
	if err := db.InsertPricingEntry(testPrice); err != nil {
		t.Fatalf("failed to insert test price: %v", err)
	}

	lookupEngine, err := lookup.NewEngine(lookup.Config{DB: db})
	if err != nil {
		t.Fatalf("failed to create lookup engine: %v", err)
	}

	// Create registry and register handlers.
	registry := handlers.NewRegistry()
	ec2Handler := aws.NewEC2Handler()
	if err := registry.Register(ec2Handler); err != nil {
		t.Fatalf("failed to register EC2 handler: %v", err)
	}

	// Create calculator.
	calculator, err := estimate.NewCalculator(estimate.Config{
		Registry:     registry,
		LookupEngine: lookupEngine,
	})
	if err != nil {
		t.Fatalf("failed to create calculator: %v", err)
	}

	tests := []struct {
		name              string
		resourceChanges   []parser.ResourceChange
		wantTotalCost     float64
		wantProviderCount int
		wantUnknownCount  int
	}{
		{
			name: "single create operation",
			resourceChanges: []parser.ResourceChange{
				{
					Address: "aws_instance.example",
					Type:    "aws_instance",
					Change: parser.Change{
						Actions: []string{"create"},
						After: map[string]interface{}{
							"instance_type": "t3.micro",
							"region":        "us-east-1",
						},
					},
				},
			},
			wantTotalCost:     0.0104 * 730, // Monthly cost
			wantProviderCount: 1,
			wantUnknownCount:  0,
		},
		{
			name: "create and delete operations",
			resourceChanges: []parser.ResourceChange{
				{
					Address: "aws_instance.new",
					Type:    "aws_instance",
					Change: parser.Change{
						Actions: []string{"create"},
						After: map[string]interface{}{
							"instance_type": "t3.micro",
							"region":        "us-east-1",
						},
					},
				},
				{
					Address: "aws_instance.old",
					Type:    "aws_instance",
					Change: parser.Change{
						Actions: []string{"delete"},
						Before: map[string]interface{}{
							"instance_type": "t3.micro",
							"region":        "us-east-1",
						},
					},
				},
			},
			wantTotalCost:     0, // Create + Delete = 0 net cost
			wantProviderCount: 1,
			wantUnknownCount:  0,
		},
		{
			name: "unknown resource type",
			resourceChanges: []parser.ResourceChange{
				{
					Address: "aws_unknown_resource.example",
					Type:    "aws_unknown_resource",
					Change: parser.Change{
						Actions: []string{"create"},
						After:   map[string]interface{}{},
					},
				},
			},
			wantTotalCost:     0,
			wantProviderCount: 0,
			wantUnknownCount:  1,
		},
		{
			name: "no-op change",
			resourceChanges: []parser.ResourceChange{
				{
					Address: "aws_instance.example",
					Type:    "aws_instance",
					Change: parser.Change{
						Actions: []string{"no-op"},
						After: map[string]interface{}{
							"instance_type": "t3.micro",
						},
					},
				},
			},
			wantTotalCost:     0,
			wantProviderCount: 0,
			wantUnknownCount:  0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := calculator.Calculate(ctx, tt.resourceChanges)
			if err != nil {
				t.Fatalf("Calculate() error = %v", err)
			}

			if result == nil {
				t.Fatal("Calculate() returned nil")
			}

			if len(result.ResourceEstimates) != len(tt.resourceChanges) {
				t.Errorf("ResourceEstimates length = %v, want %v", len(result.ResourceEstimates), len(tt.resourceChanges))
			}

			// Allow small floating point differences.
			if result.TotalCost < tt.wantTotalCost*0.99 || result.TotalCost > tt.wantTotalCost*1.01 {
				t.Errorf("TotalCost = %v, want approximately %v", result.TotalCost, tt.wantTotalCost)
			}

			if len(result.ProviderCosts) != tt.wantProviderCount {
				t.Errorf("ProviderCosts count = %v, want %v", len(result.ProviderCosts), tt.wantProviderCount)
			}

			if len(result.UnknownResources) != tt.wantUnknownCount {
				t.Errorf("UnknownResources count = %v, want %v", len(result.UnknownResources), tt.wantUnknownCount)
			}
		})
	}
}

func TestCalculator_getResourceConfig(t *testing.T) {
	calc := &estimate.Calculator{}

	tests := []struct {
		name   string
		change parser.ResourceChange
		want   map[string]interface{}
	}{
		{
			name: "create action uses after",
			change: parser.ResourceChange{
				Change: parser.Change{
					Actions: []string{"create"},
					After:   map[string]interface{}{"key": "value"},
					Before:  map[string]interface{}{"old": "data"},
				},
			},
			want: map[string]interface{}{"key": "value"},
		},
		{
			name: "delete action uses before",
			change: parser.ResourceChange{
				Change: parser.Change{
					Actions: []string{"delete"},
					After:   map[string]interface{}{"key": "value"},
					Before:  map[string]interface{}{"old": "data"},
				},
			},
			want: map[string]interface{}{"old": "data"},
		},
		{
			name: "update action uses after",
			change: parser.ResourceChange{
				Change: parser.Change{
					Actions: []string{"update"},
					After:   map[string]interface{}{"key": "new"},
					Before:  map[string]interface{}{"key": "old"},
				},
			},
			want: map[string]interface{}{"key": "new"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := calc.GetResourceConfig(tt.change)
			if len(got) != len(tt.want) {
				t.Errorf("getResourceConfig() length = %v, want %v", len(got), len(tt.want))
			}
			for k, v := range tt.want {
				if got[k] != v {
					t.Errorf("getResourceConfig()[%v] = %v, want %v", k, got[k], v)
				}
			}
		})
	}
}

func TestCalculator_adjustCostForAction(t *testing.T) {
	calc := &estimate.Calculator{}

	tests := []struct {
		name     string
		estimate *handlers.Estimate
		actions  []string
		want     float64
	}{
		{
			name: "create action - positive cost",
			estimate: &handlers.Estimate{
				Cost: 100.0,
			},
			actions: []string{"create"},
			want:    100.0,
		},
		{
			name: "delete action - negative cost",
			estimate: &handlers.Estimate{
				Cost: 100.0,
			},
			actions: []string{"delete"},
			want:    -100.0,
		},
		{
			name: "update action - positive cost",
			estimate: &handlers.Estimate{
				Cost: 50.0,
			},
			actions: []string{"update"},
			want:    50.0,
		},
		{
			name: "replace action - positive cost",
			estimate: &handlers.Estimate{
				Cost: 100.0,
			},
			actions: []string{"create", "delete"},
			want:    100.0,
		},
		{
			name:     "nil estimate",
			estimate: nil,
			actions:  []string{"create"},
			want:     0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := calc.AdjustCostForAction(tt.estimate, tt.actions)
			if got != tt.want {
				t.Errorf("adjustCostForAction() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestCalculator_calculateOverallConfidence(t *testing.T) {
	calc := &estimate.Calculator{}

	tests := []struct {
		name      string
		estimates []estimate.ResourceEstimate
		want      handlers.Confidence
	}{
		{
			name: "all exact",
			estimates: []estimate.ResourceEstimate{
				{Estimate: &handlers.Estimate{Confidence: handlers.ConfidenceExact}},
				{Estimate: &handlers.Estimate{Confidence: handlers.ConfidenceExact}},
			},
			want: handlers.ConfidenceExact,
		},
		{
			name: "mixed exact and estimate",
			estimates: []estimate.ResourceEstimate{
				{Estimate: &handlers.Estimate{Confidence: handlers.ConfidenceExact}},
				{Estimate: &handlers.Estimate{Confidence: handlers.ConfidenceEstimate}},
			},
			want: handlers.ConfidenceEstimate,
		},
		{
			name: "has unknown",
			estimates: []estimate.ResourceEstimate{
				{Estimate: &handlers.Estimate{Confidence: handlers.ConfidenceExact}},
				{Estimate: &handlers.Estimate{Confidence: handlers.ConfidenceUnknown}},
			},
			want: handlers.ConfidenceUnknown,
		},
		{
			name:      "empty estimates",
			estimates: []estimate.ResourceEstimate{},
			want:      handlers.ConfidenceUnknown,
		},
		{
			name: "nil estimates",
			estimates: []estimate.ResourceEstimate{
				{Estimate: nil},
				{Estimate: nil},
			},
			want: handlers.ConfidenceUnknown,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := calc.CalculateOverallConfidence(tt.estimates)
			if got != tt.want {
				t.Errorf("calculateOverallConfidence() = %v, want %v", got, tt.want)
			}
		})
	}
}
