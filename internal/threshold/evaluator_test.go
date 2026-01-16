package threshold

import (
	"testing"

	"github.com/raafeh/terraquote/internal/config"
	"github.com/raafeh/terraquote/internal/estimate"
)

func TestEvaluator_EvaluateThresholds(t *testing.T) {
	tests := []struct {
		name            string
		result          *estimate.Result
		thresholdConfig *config.ThresholdConfig
		baseline        *Baseline
		environment     string
		addresses       []string
		wantExceeded    bool
		wantAction      string
	}{
		{
			name: "no thresholds configured",
			result: &estimate.Result{
				TotalCost: 1000.0,
			},
			thresholdConfig: nil,
			wantExceeded:    false,
			wantAction:      "warn",
		},
		{
			name: "within monthly threshold",
			result: &estimate.Result{
				TotalCost: 300.0,
			},
			thresholdConfig: &config.ThresholdConfig{
				Default: config.ThresholdRule{
					MonthlyIncrease: 500.0,
					Action:          "fail",
				},
			},
			wantExceeded: false,
			wantAction:   "fail",
		},
		{
			name: "exceeds monthly threshold",
			result: &estimate.Result{
				TotalCost: 750.0,
			},
			thresholdConfig: &config.ThresholdConfig{
				Default: config.ThresholdRule{
					MonthlyIncrease: 500.0,
					Action:          "fail",
				},
			},
			wantExceeded: true,
			wantAction:   "fail",
		},
		{
			name: "exceeds percentage threshold",
			result: &estimate.Result{
				TotalCost: 1350.0,
			},
			thresholdConfig: &config.ThresholdConfig{
				Default: config.ThresholdRule{
					PercentageIncrease: 25.0,
					Action:             "fail",
				},
			},
			baseline: &Baseline{
				TotalCost: 1000.0,
			},
			wantExceeded: true,
			wantAction:   "fail",
		},
		{
			name: "within percentage threshold",
			result: &estimate.Result{
				TotalCost: 150.0, // Change of $150 from $1000 baseline = 15% increase
			},
			thresholdConfig: &config.ThresholdConfig{
				Default: config.ThresholdRule{
					PercentageIncrease: 25.0,
					Action:             "fail",
				},
			},
			baseline: &Baseline{
				TotalCost: 1000.0,
			},
			wantExceeded: false,
			wantAction:   "fail",
		},
		{
			name: "environment-specific threshold",
			result: &estimate.Result{
				TotalCost: 250.0,
			},
			thresholdConfig: &config.ThresholdConfig{
				Default: config.ThresholdRule{
					MonthlyIncrease: 500.0,
					Action:          "fail",
				},
				Environments: map[string]config.ThresholdRule{
					"production": {
						MonthlyIncrease: 200.0,
						Action:          "fail",
					},
				},
			},
			environment:  "production",
			wantExceeded: true,
			wantAction:   "fail",
		},
		{
			name: "path-specific threshold",
			result: &estimate.Result{
				TotalCost: 250.0,
			},
			thresholdConfig: &config.ThresholdConfig{
				Default: config.ThresholdRule{
					MonthlyIncrease: 500.0,
					Action:          "fail",
				},
				Paths: map[string]config.ThresholdRule{
					"production/": {
						MonthlyIncrease: 200.0,
						Action:          "fail",
					},
				},
			},
			addresses:    []string{"module.production.aws_instance.web"},
			wantExceeded: true,
			wantAction:   "fail",
		},
		{
			name: "warn action",
			result: &estimate.Result{
				TotalCost: 750.0,
			},
			thresholdConfig: &config.ThresholdConfig{
				Default: config.ThresholdRule{
					MonthlyIncrease: 500.0,
					Action:          "warn",
				},
			},
			wantExceeded: true,
			wantAction:   "warn",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			evaluator := NewEvaluator()
			eval, err := evaluator.EvaluateThresholds(
				tt.result,
				tt.thresholdConfig,
				tt.baseline,
				tt.environment,
				tt.addresses,
			)
			if err != nil {
				t.Fatalf("EvaluateThresholds() error = %v", err)
			}

			if eval.Exceeded != tt.wantExceeded {
				t.Errorf("EvaluateThresholds() Exceeded = %v, want %v", eval.Exceeded, tt.wantExceeded)
			}
			if eval.Action != tt.wantAction {
				t.Errorf("EvaluateThresholds() Action = %s, want %s", eval.Action, tt.wantAction)
			}
		})
	}
}

func TestEvaluator_matchesPath(t *testing.T) {
	tests := []struct {
		name    string
		address string
		pattern string
		want    bool
	}{
		{
			name:    "module path match",
			address: "module.production.aws_instance.web",
			pattern: "production",
			want:    true,
		},
		{
			name:    "module path no match",
			address: "module.development.aws_instance.web",
			pattern: "production",
			want:    false,
		},
		{
			name:    "path prefix match",
			address: "production/aws_instance.web",
			pattern: "production/",
			want:    true,
		},
		{
			name:    "exact match",
			address: "production",
			pattern: "production",
			want:    true,
		},
	}

	evaluator := NewEvaluator()
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := evaluator.matchesPath(tt.address, tt.pattern)
			if got != tt.want {
				t.Errorf("matchesPath(%q, %q) = %v, want %v", tt.address, tt.pattern, got, tt.want)
			}
		})
	}
}

func TestGetResourceAddresses(t *testing.T) {
	result := &estimate.Result{
		ResourceEstimates: []estimate.ResourceEstimate{
			{Address: "aws_instance.web"},
			{Address: "aws_instance.db"},
			{Address: "module.vpc.aws_instance.app"},
		},
	}

	addresses := GetResourceAddresses(result)
	if len(addresses) != 3 {
		t.Errorf("GetResourceAddresses() returned %d addresses, want 3", len(addresses))
	}

	expected := []string{"aws_instance.web", "aws_instance.db", "module.vpc.aws_instance.app"}
	for i, addr := range expected {
		if addresses[i] != addr {
			t.Errorf("GetResourceAddresses() [%d] = %q, want %q", i, addresses[i], addr)
		}
	}
}
