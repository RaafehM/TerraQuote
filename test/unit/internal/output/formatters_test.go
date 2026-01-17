//go:build unit
// +build unit

package output_test

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"

	"github.com/raafeh/terraquote/internal/estimate"
	"github.com/raafeh/terraquote/internal/handlers"
	"github.com/raafeh/terraquote/internal/output"
	"github.com/raafeh/terraquote/internal/pricing/lookup"
)

func TestTableFormatter_Format(t *testing.T) {
	formatter := output.NewTableFormatter()

	tests := []struct {
		name   string
		result *estimate.Result
		want   []string // Substrings that should be in output
	}{
		{
			name: "result with estimates",
			result: &estimate.Result{
				ResourceEstimates: []estimate.ResourceEstimate{
					{
						Address: "aws_instance.example",
						Type:    "aws_instance",
						Actions: []string{"create"},
						Estimate: &handlers.Estimate{
							Cost:       43.80,
							Confidence: handlers.ConfidenceExact,
							Source:     lookup.SourceCache,
						},
					},
				},
				TotalCost:     43.80,
				ProviderCosts: map[string]float64{"aws": 43.80},
				Confidence:    handlers.ConfidenceExact,
			},
			want: []string{
				"Monthly Cost Estimate",
				"aws_instance.example",
				"$43.80/month",
				"Total Monthly Cost Change",
			},
		},
		{
			name: "empty result",
			result: &estimate.Result{
				ResourceEstimates: []estimate.ResourceEstimate{},
				TotalCost:         0,
				ProviderCosts:     make(map[string]float64),
				Confidence:        handlers.ConfidenceUnknown,
			},
			want: []string{
				"No resource changes",
			},
		},
		{
			name: "result with unknown resources",
			result: &estimate.Result{
				ResourceEstimates: []estimate.ResourceEstimate{
					{
						Address: "aws_unknown.example",
						Type:    "aws_unknown_resource",
						Actions: []string{"create"},
						Estimate: &handlers.Estimate{
							Cost:       0,
							Confidence: handlers.ConfidenceUnknown,
						},
					},
				},
				TotalCost:        0,
				ProviderCosts:    make(map[string]float64),
				Confidence:       handlers.ConfidenceUnknown,
				UnknownResources: []string{"aws_unknown_resource"},
			},
			want: []string{
				"Warning",
				"aws_unknown_resource",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var buf bytes.Buffer
			err := formatter.Format(&buf, tt.result)
			if err != nil {
				t.Fatalf("Format() error = %v", err)
			}

			outputStr := buf.String()
			for _, want := range tt.want {
				if !strings.Contains(outputStr, want) {
					t.Errorf("Format() output does not contain %q. Output:\n%s", want, outputStr)
				}
			}
		})
	}
}

func TestJSONFormatter_Format(t *testing.T) {
	formatter := output.NewJSONFormatter()

	result := &estimate.Result{
		ResourceEstimates: []estimate.ResourceEstimate{
			{
				Address: "aws_instance.example",
				Type:    "aws_instance",
				Actions: []string{"create"},
				Estimate: &handlers.Estimate{
					Cost:       43.80,
					Confidence: handlers.ConfidenceExact,
					Source:     lookup.SourceCache,
					Details:    "test details",
				},
			},
		},
		TotalCost:     43.80,
		ProviderCosts: map[string]float64{"aws": 43.80},
		Confidence:    handlers.ConfidenceExact,
	}

	var buf bytes.Buffer
	err := formatter.Format(&buf, result)
	if err != nil {
		t.Fatalf("Format() error = %v", err)
	}

	outputStr := buf.String()

	// Verify it's valid JSON.
	var jsonResult output.JSONResult
	if err := json.Unmarshal(buf.Bytes(), &jsonResult); err != nil {
		t.Fatalf("Format() output is not valid JSON: %v", err)
	}

	// Verify content.
	if jsonResult.TotalCost != 43.80 {
		t.Errorf("JSON TotalCost = %v, want 43.80", jsonResult.TotalCost)
	}

	if len(jsonResult.Resources) != 1 {
		t.Errorf("JSON Resources length = %v, want 1", len(jsonResult.Resources))
	}

	if jsonResult.Resources[0].Address != "aws_instance.example" {
		t.Errorf("JSON Resource Address = %v, want aws_instance.example", jsonResult.Resources[0].Address)
	}

	// Verify JSON contains expected fields.
	if !strings.Contains(outputStr, "total_cost") {
		t.Error("JSON output missing 'total_cost' field")
	}
	if !strings.Contains(outputStr, "resources") {
		t.Error("JSON output missing 'resources' field")
	}
}

func TestDetailedFormatter_Format(t *testing.T) {
	formatter := output.NewDetailedFormatter()

	result := &estimate.Result{
		ResourceEstimates: []estimate.ResourceEstimate{
			{
				Address: "aws_instance.example",
				Type:    "aws_instance",
				Actions: []string{"create"},
				Estimate: &handlers.Estimate{
					Cost:       43.80,
					Confidence: handlers.ConfidenceExact,
					Source:     lookup.SourceCache,
					Details:    "Instance: t3.micro, Region: us-east-1",
				},
			},
		},
		TotalCost:     43.80,
		ProviderCosts: map[string]float64{"aws": 43.80},
		Confidence:    handlers.ConfidenceExact,
	}

	var buf bytes.Buffer
	err := formatter.Format(&buf, result)
	if err != nil {
		t.Fatalf("Format() error = %v", err)
	}

	outputStr2 := buf.String()

	want := []string{
		"Monthly Cost Estimate - Detailed Report",
		"AWS Resources",
		"aws_instance.example",
		"$43.80/month",
		"Grand Total",
	}

	for _, w := range want {
		if !strings.Contains(outputStr2, w) {
			t.Errorf("Format() output does not contain %q. Output:\n%s", w, outputStr2)
		}
	}
}

func TestGetActionSymbol(t *testing.T) {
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
			got := output.GetActionSymbol(tt.actions)
			if got != tt.want {
				t.Errorf("output.getActionSymbol() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestFormatCost(t *testing.T) {
	tests := []struct {
		name string
		cost float64
		want string
	}{
		{
			name: "positive cost",
			cost: 43.80,
			want: "$43.80/month",
		},
		{
			name: "negative cost",
			cost: -43.80,
			want: "-$43.80/month",
		},
		{
			name: "zero cost",
			cost: 0,
			want: "$0.00/month",
		},
		{
			name: "large cost",
			cost: 1234.56,
			want: "$1234.56/month",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := output.FormatCost(tt.cost)
			if got != tt.want {
				t.Errorf("output.formatCost() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestFormatConfidence(t *testing.T) {
	tests := []struct {
		name       string
		confidence handlers.Confidence
		want       string
	}{
		{
			name:       "exact confidence",
			confidence: handlers.ConfidenceExact,
			want:       "High (exact pricing)",
		},
		{
			name:       "estimate confidence",
			confidence: handlers.ConfidenceEstimate,
			want:       "Medium (estimated pricing)",
		},
		{
			name:       "unknown confidence",
			confidence: handlers.ConfidenceUnknown,
			want:       "Low (pricing unknown)",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := output.FormatConfidence(tt.confidence)
			if got != tt.want {
				t.Errorf("output.formatConfidence() = %v, want %v", got, tt.want)
			}
		})
	}
}
