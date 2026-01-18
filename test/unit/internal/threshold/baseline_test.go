//go:build unit
// +build unit

package threshold_test

import (
	"os"
	"testing"
	"time"

	"github.com/raafeh/terraquote/internal/estimate"
	"github.com/raafeh/terraquote/internal/threshold"
)

func TestLoadBaseline(t *testing.T) {
	tests := []struct {
		name     string
		fileData string
		wantCost float64
		wantErr  bool
	}{
		{
			name: "valid baseline file",
			fileData: `{
  "total_cost": 1000.0,
  "timestamp": "2025-01-11T12:00:00Z",
  "source": "file"
}`,
			wantCost: 1000.0,
			wantErr:  false,
		},
		{
			name: "baseline file without timestamp",
			fileData: `{
  "total_cost": 500.0
}`,
			wantCost: 500.0,
			wantErr:  false,
		},
		{
			name:     "invalid JSON",
			fileData: `{invalid json}`,
			wantCost: 0,
			wantErr:  true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Create temporary file.
			tmpFile, err := os.CreateTemp("", "baseline-*.json")
			if err != nil {
				t.Fatalf("Failed to create temp file: %v", err)
			}
			defer os.Remove(tmpFile.Name())
			defer tmpFile.Close()

			if _, err := tmpFile.WriteString(tt.fileData); err != nil {
				t.Fatalf("Failed to write test data: %v", err)
			}
			tmpFile.Close()

			baseline, err := threshold.LoadBaseline(tmpFile.Name())
			if (err != nil) != tt.wantErr {
				t.Errorf("threshold.LoadBaseline() error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			if !tt.wantErr {
				if baseline.TotalCost != tt.wantCost {
					t.Errorf("threshold.LoadBaseline() TotalCost = %f, want %f", baseline.TotalCost, tt.wantCost)
				}
				if baseline.Source != "file" {
					t.Errorf("threshold.LoadBaseline() Source = %s, want file", baseline.Source)
				}
			}
		})
	}
}

func TestSaveBaseline(t *testing.T) {
	baseline := &threshold.Baseline{
		TotalCost: 1000.0,
		Timestamp: time.Date(2025, 1, 11, 12, 0, 0, 0, time.UTC),
		Source:    "test",
	}

	tmpFile, err := os.CreateTemp("", "baseline-*.json")
	if err != nil {
		t.Fatalf("Failed to create temp file: %v", err)
	}
	defer os.Remove(tmpFile.Name())
	tmpFile.Close()

	if err := threshold.SaveBaseline(baseline, tmpFile.Name()); err != nil {
		t.Fatalf("threshold.SaveBaseline() error = %v", err)
	}

	// Load it back and verify.
	loaded, err := threshold.LoadBaseline(tmpFile.Name())
	if err != nil {
		t.Fatalf("Failed to load saved baseline: %v", err)
	}

	if loaded.TotalCost != baseline.TotalCost {
		t.Errorf("Saved baseline TotalCost = %f, want %f", loaded.TotalCost, baseline.TotalCost)
	}
	if loaded.Source != baseline.Source {
		t.Errorf("Saved baseline Source = %s, want %s", loaded.Source, baseline.Source)
	}
}

func TestCalculateBaselineFromResult(t *testing.T) {
	tests := []struct {
		name   string
		result *estimate.Result
		want   float64
	}{
		{
			name: "valid result",
			result: &estimate.Result{
				TotalCost: 1500.0,
			},
			want: 1500.0,
		},
		{
			name:   "nil result",
			result: nil,
			want:   0.0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			baseline := threshold.CalculateBaselineFromResult(tt.result)
			if baseline.TotalCost != tt.want {
				t.Errorf("threshold.CalculateBaselineFromResult() TotalCost = %f, want %f", baseline.TotalCost, tt.want)
			}
			if baseline.Source != "result" {
				t.Errorf("threshold.CalculateBaselineFromResult() Source = %s, want result", baseline.Source)
			}
		})
	}
}
