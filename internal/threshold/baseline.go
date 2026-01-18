package threshold

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"time"

	"github.com/raafeh/terraquote/internal/estimate"
	"github.com/raafeh/terraquote/internal/parser"
)

// Baseline represents a baseline cost for percentage threshold calculations.
type Baseline struct {
	// TotalCost is the total monthly cost of the baseline.
	TotalCost float64
	// Timestamp is when the baseline was calculated.
	Timestamp time.Time
	// Source is the source of the baseline (e.g., "file", "state").
	Source string
}

// BaselineFile represents the JSON structure of a baseline file.
type BaselineFile struct {
	// TotalCost is the total monthly cost.
	TotalCost float64 `json:"total_cost"`
	// Timestamp is the timestamp when baseline was calculated (RFC3339 format).
	Timestamp string `json:"timestamp,omitempty"`
	// Source is the source of the baseline.
	Source string `json:"source,omitempty"`
}

// LoadBaseline loads a baseline from a JSON file.
func LoadBaseline(filePath string) (*Baseline, error) {
	if filePath == "" {
		return nil, fmt.Errorf("baseline file path is required")
	}

	data, err := os.ReadFile(filePath)
	if err != nil {
		return nil, fmt.Errorf("failed to read baseline file: %w", err)
	}

	var baselineFile BaselineFile
	if err := json.Unmarshal(data, &baselineFile); err != nil {
		return nil, fmt.Errorf("failed to parse baseline file: %w", err)
	}

	baseline := &Baseline{
		TotalCost: baselineFile.TotalCost,
		Source:    "file",
	}

	// Parse timestamp if present.
	if baselineFile.Timestamp != "" {
		timestamp, err := time.Parse(time.RFC3339, baselineFile.Timestamp)
		if err != nil {
			// Try alternative formats.
			timestamp, err = time.Parse(time.RFC3339Nano, baselineFile.Timestamp)
			if err != nil {
				return nil, fmt.Errorf("failed to parse timestamp: %w", err)
			}
		}
		baseline.Timestamp = timestamp
	} else {
		// Use file modification time if timestamp not in file.
		info, err := os.Stat(filePath)
		if err == nil {
			baseline.Timestamp = info.ModTime()
		} else {
			baseline.Timestamp = time.Now()
		}
	}

	if baselineFile.Source != "" {
		baseline.Source = baselineFile.Source
	}

	return baseline, nil
}

// SaveBaseline saves a baseline to a JSON file.
func SaveBaseline(baseline *Baseline, filePath string) error {
	if baseline == nil {
		return fmt.Errorf("baseline cannot be nil")
	}

	baselineFile := BaselineFile{
		TotalCost: baseline.TotalCost,
		Source:    baseline.Source,
	}

	if !baseline.Timestamp.IsZero() {
		baselineFile.Timestamp = baseline.Timestamp.Format(time.RFC3339)
	}

	data, err := json.MarshalIndent(baselineFile, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal baseline: %w", err)
	}

	if err := os.WriteFile(filePath, data, 0600); err != nil {
		return fmt.Errorf("failed to write baseline file: %w", err)
	}

	return nil
}

// CalculateBaselineFromState calculates a baseline cost from a Terraform plan file
// representing the current state. This is used to establish a baseline for percentage
// threshold calculations.
func CalculateBaselineFromState(
	planFile string,
	calculator *estimate.Calculator,
) (*Baseline, error) {
	if planFile == "" {
		return nil, fmt.Errorf("plan file path is required")
	}
	if calculator == nil {
		return nil, fmt.Errorf("calculator is required")
	}

	// Parse plan file.
	plan, err := parser.ParsePlanFile(planFile)
	if err != nil {
		return nil, fmt.Errorf("failed to parse plan file: %w", err)
	}

	// Extract resource changes.
	resourceChanges := parser.ExtractResourceChanges(plan)

	// Calculate costs using the calculator.
	ctx := context.Background()
	result, err := calculator.Calculate(ctx, resourceChanges)
	if err != nil {
		return nil, fmt.Errorf("failed to calculate baseline costs: %w", err)
	}

	return &Baseline{
		TotalCost: result.TotalCost,
		Timestamp: time.Now(),
		Source:    "state",
	}, nil
}

// CalculateBaselineFromResult creates a baseline from an existing estimation result.
// This is useful when you want to use a previous estimation as a baseline.
func CalculateBaselineFromResult(result *estimate.Result) *Baseline {
	if result == nil {
		return &Baseline{
			TotalCost: 0,
			Timestamp: time.Now(),
			Source:    "result",
		}
	}

	return &Baseline{
		TotalCost: result.TotalCost,
		Timestamp: time.Now(),
		Source:    "result",
	}
}
