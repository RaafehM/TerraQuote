package parser

import (
	"encoding/json"
	"fmt"
	"os"
)

// ParsePlanFile reads and parses a Terraform plan JSON file.
// It validates the plan format and returns a Plan struct or an error.
func ParsePlanFile(filePath string) (*Plan, error) {
	data, err := os.ReadFile(filePath)
	if err != nil {
		return nil, fmt.Errorf("failed to read plan file: %w", err)
	}

	return ParsePlanJSON(data)
}

// ParsePlanJSON parses Terraform plan JSON data.
// It validates the plan format and returns a Plan struct or an error.
func ParsePlanJSON(data []byte) (*Plan, error) {
	var plan Plan
	if err := json.Unmarshal(data, &plan); err != nil {
		return nil, fmt.Errorf("failed to parse plan JSON: %w", err)
	}

	// Validate plan format.
	if err := validatePlan(&plan); err != nil {
		return nil, fmt.Errorf("invalid plan format: %w", err)
	}

	return &plan, nil
}

// validatePlan validates that a plan has the required fields and a supported format version.
func validatePlan(plan *Plan) error {
	// Check format_version is present.
	if plan.FormatVersion == "" {
		return fmt.Errorf("missing required field: format_version")
	}

	// Check format version is supported.
	supportedVersions := map[string]bool{
		"0.1": true,
		"0.2": true,
	}
	if !supportedVersions[plan.FormatVersion] {
		return fmt.Errorf("unsupported format version: %s (supported versions: 0.1, 0.2)", plan.FormatVersion)
	}

	// NOTE: resource_changes and planned_values are optional fields.
	// A plan might have no changes (empty plan), which is valid.

	return nil
}
