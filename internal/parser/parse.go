package parser

import (
	"encoding/json"
	"fmt"

	"github.com/raafeh/terraquote/internal/errors"
)

// ParsePlanFile reads and parses a Terraform plan JSON file.
// It automatically chooses between streaming and standard parsing based on file size.
// For files larger than 10MB, it uses streaming for better memory efficiency.
func ParsePlanFile(filePath string) (*Plan, error) {
	return ParsePlanFileStreaming(filePath)
}

// ParsePlanJSON parses Terraform plan JSON data.
// It validates the plan format and returns a Plan struct or an error.
func ParsePlanJSON(data []byte) (*Plan, error) {
	var plan Plan
	if err := json.Unmarshal(data, &plan); err != nil {
		return nil, &errors.ParseError{
			Message: "failed to parse plan JSON",
			Err:     err,
		}
	}

	// Validate plan format.
	if err := ValidatePlan(&plan); err != nil {
		return nil, &errors.ParseError{
			Message: "invalid plan format",
			Err:     err,
		}
	}

	return &plan, nil
}

// ValidatePlan validates that a plan has the required fields and a supported format version.
// This function is exported for testing purposes.
func ValidatePlan(plan *Plan) error {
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
