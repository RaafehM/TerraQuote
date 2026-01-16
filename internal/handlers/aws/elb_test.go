package aws

import (
	"context"
	"testing"

	"github.com/raafeh/terraquote/internal/handlers"
	"github.com/raafeh/terraquote/internal/pricing/cache"
	"github.com/raafeh/terraquote/internal/pricing/lookup"
)

func TestNewELBHandler(t *testing.T) {
	handler := NewELBHandler()

	if handler == nil {
		t.Fatal("NewELBHandler() returned nil")
	}

	if handler.ResourceType() != "aws_lb" {
		t.Errorf("ResourceType() = %v, want aws_lb", handler.ResourceType())
	}
}

func TestNewCLBHandler(t *testing.T) {
	handler := NewCLBHandler()

	if handler == nil {
		t.Fatal("NewCLBHandler() returned nil")
	}

	if handler.ResourceType() != "aws_elb" {
		t.Errorf("ResourceType() = %v, want aws_elb", handler.ResourceType())
	}
}

func TestELBHandler_EstimateCost(t *testing.T) {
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

	handler := NewELBHandler()

	tests := []struct {
		name           string
		resourceConfig map[string]interface{}
		wantFound      bool
		wantCost       float64
		wantConfidence handlers.Confidence
	}{
		{
			name: "Application Load Balancer",
			resourceConfig: map[string]interface{}{
				"load_balancer_type": "application",
				"region":             "us-east-1",
			},
			wantFound:      true,
			wantCost:       0.0, // Will be calculated
			wantConfidence: handlers.ConfidenceEstimate,
		},
		{
			name: "Network Load Balancer",
			resourceConfig: map[string]interface{}{
				"load_balancer_type": "network",
				"region":             "us-east-1",
			},
			wantFound:      true,
			wantCost:       0.0,
			wantConfidence: handlers.ConfidenceEstimate,
		},
		{
			name: "default type when not specified",
			resourceConfig: map[string]interface{}{
				"region": "us-east-1",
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
				if estimate.Cost <= 0 {
					t.Errorf("EstimateCost() Cost = %v, want > 0", estimate.Cost)
				}
			}
		})
	}
}

func TestELBHandler_normalizeLoadBalancerType(t *testing.T) {
	handler := NewELBHandler()

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "application",
			input: "application",
			want:  "application",
		},
		{
			name:  "alb abbreviation",
			input: "alb",
			want:  "application",
		},
		{
			name:  "network",
			input: "network",
			want:  "network",
		},
		{
			name:  "nlb abbreviation",
			input: "nlb",
			want:  "network",
		},
		{
			name:  "classic",
			input: "classic",
			want:  "classic",
		},
		{
			name:  "unknown defaults to application",
			input: "unknown",
			want:  "application",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := handler.normalizeLoadBalancerType(tt.input)
			if got != tt.want {
				t.Errorf("normalizeLoadBalancerType(%v) = %v, want %v", tt.input, got, tt.want)
			}
		})
	}
}

func TestELBHandler_estimateBaseCost(t *testing.T) {
	handler := NewELBHandler()

	tests := []struct {
		name   string
		lbType string
		want   float64
	}{
		{
			name:   "application load balancer",
			lbType: "application",
			want:   16.43,
		},
		{
			name:   "network load balancer",
			lbType: "network",
			want:   16.43,
		},
		{
			name:   "classic load balancer",
			lbType: "classic",
			want:   18.25,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := handler.estimateBaseCost(tt.lbType)
			if got != tt.want {
				t.Errorf("estimateBaseCost(%v) = %v, want %v", tt.lbType, got, tt.want)
			}
		})
	}
}
