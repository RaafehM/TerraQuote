//go:build unit
// +build unit

package output_test

import (
	"bytes"
	"strings"
	"testing"

	"github.com/raafeh/terraquote/internal/estimate"
	"github.com/raafeh/terraquote/internal/handlers"
	"github.com/raafeh/terraquote/internal/output"
)

func TestNewGitHubFormatter(t *testing.T) {
	formatter := output.NewGitHubFormatter()
	if formatter == nil {
		t.Fatal("output.NewGitHubFormatter() returned nil")
	}
	if formatter.GetSignificantChanges() == nil {
		t.Error("output.NewGitHubFormatter() significantChanges is nil")
	}
}

func TestGitHubFormatter_Format_NoChanges(t *testing.T) {
	formatter := output.NewGitHubFormatter()
	result := &estimate.Result{
		ResourceEstimates: []estimate.ResourceEstimate{},
	}

	var buf bytes.Buffer
	err := formatter.Format(&buf, result)
	if err != nil {
		t.Fatalf("Format() error = %v", err)
	}

	output := buf.String()
	if !strings.Contains(output, "No infrastructure changes") {
		t.Error("Format() should include 'No infrastructure changes' message")
	}
	if !strings.Contains(output, "💰") {
		t.Error("Format() should include cost emoji")
	}
}

func TestGitHubFormatter_Format_WithChanges(t *testing.T) {
	formatter := output.NewGitHubFormatter()
	result := &estimate.Result{
		ResourceEstimates: []estimate.ResourceEstimate{
			{
				Address: "aws_instance.test",
				Type:    "aws_instance",
				Actions: []string{"create"},
				Estimate: &handlers.Estimate{
					Cost:       100.0,
					Confidence: handlers.ConfidenceExact,
				},
			},
		},
		TotalCost:     100.0,
		FixedCost:     100.0,
		ProviderCosts: map[string]float64{"aws": 100.0},
		Confidence:    handlers.ConfidenceExact,
	}

	var buf bytes.Buffer
	err := formatter.Format(&buf, result)
	if err != nil {
		t.Fatalf("Format() error = %v", err)
	}

	output := buf.String()
	if !strings.Contains(output, "💰 Cost Estimate") {
		t.Error("Format() should include header")
	}
	if !strings.Contains(output, "Monthly Cost Change") {
		t.Error("Format() should include cost change")
	}
	if !strings.Contains(output, "Summary") {
		t.Error("Format() should include summary section")
	}
	if !strings.Contains(output, "Cost Breakdown by Provider") {
		t.Error("Format() should include provider breakdown")
	}
	if !strings.Contains(output, "View Detailed Breakdown") {
		t.Error("Format() should include detailed breakdown")
	}
}

func TestGitHubFormatter_SetSignificantChanges(t *testing.T) {
	formatter := output.NewGitHubFormatter()
	changes := []output.SignificantChange{
		{Address: "aws_instance.test", Cost: 150.0, Action: "create"},
		{Address: "aws_rds.database", Cost: 200.0, Action: "create"},
	}

	formatter.SetSignificantChanges(changes)
	if len(formatter.GetSignificantChanges()) != 2 {
		t.Errorf("SetSignificantChanges() set %d changes, want 2", len(formatter.GetSignificantChanges()))
	}
}

func TestFormatCostForGitHub(t *testing.T) {
	tests := []struct {
		name     string
		cost     float64
		want     string
		contains string
	}{
		{
			name: "zero cost",
			cost: 0.0,
			want: "$0.00",
		},
		{
			name: "positive cost",
			cost: 100.50,
			want: "+$100.50",
		},
		{
			name: "negative cost",
			cost: -50.25,
			want: "-$50.25",
		},
		{
			name: "small positive cost",
			cost: 0.01,
			want: "+$0.01",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := output.FormatCostForGitHub(tt.cost)
			if got != tt.want {
				t.Errorf("output.formatCostForGitHub() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestGetCostEmoji(t *testing.T) {
	tests := []struct {
		name string
		cost float64
		want string
	}{
		{
			name: "negative cost",
			cost: -10.0,
			want: "✅",
		},
		{
			name: "high positive cost",
			cost: 100.0,
			want: "⚠️",
		},
		{
			name: "low positive cost",
			cost: 10.0,
			want: "",
		},
		{
			name: "zero cost",
			cost: 0.0,
			want: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := output.GetCostEmoji(tt.cost)
			if got != tt.want {
				t.Errorf("output.getCostEmoji() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestGetActionSymbolForGitHub(t *testing.T) {
	tests := []struct {
		name    string
		actions []string
		want    string
	}{
		{
			name:    "create action",
			actions: []string{"create"},
			want:    "+",
		},
		{
			name:    "delete action",
			actions: []string{"delete"},
			want:    "-",
		},
		{
			name:    "update action",
			actions: []string{"update"},
			want:    "~",
		},
		{
			name:    "replace action",
			actions: []string{"create", "delete"},
			want:    "~",
		},
		{
			name:    "no-op action",
			actions: []string{"no-op"},
			want:    "=",
		},
		{
			name:    "empty actions",
			actions: []string{},
			want:    "?",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := output.GetActionSymbolForGitHub(tt.actions)
			if got != tt.want {
				t.Errorf("output.getActionSymbolForGitHub() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestFormatConfidenceForGitHub(t *testing.T) {
	tests := []struct {
		name       string
		confidence handlers.Confidence
		want       string
	}{
		{
			name:       "exact confidence",
			confidence: handlers.ConfidenceExact,
			want:       "High",
		},
		{
			name:       "estimate confidence",
			confidence: handlers.ConfidenceEstimate,
			want:       "Partial",
		},
		{
			name:       "unknown confidence",
			confidence: handlers.ConfidenceUnknown,
			want:       "Low",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := output.FormatConfidenceForGitHub(tt.confidence)
			if got != tt.want {
				t.Errorf("formatConfidenceForGitHub() = %v, want %v", got, tt.want)
			}
		})
	}
}
