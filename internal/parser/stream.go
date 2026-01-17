package parser

import (
	"encoding/json"
	"fmt"
	"io"
	"os"

	"github.com/raafeh/terraquote/internal/errors"
	"github.com/raafeh/terraquote/internal/validation"
)

const (
	// StreamingThreshold is the file size threshold (10MB) above which streaming parser is used.
	StreamingThreshold = 10 * 1024 * 1024
)

// ParsePlanFileStreaming reads and parses a Terraform plan JSON file using streaming for large files.
// For files larger than StreamingThreshold, it uses a streaming decoder.
// For smaller files, it uses the standard unmarshal approach for better performance.
func ParsePlanFileStreaming(filePath string) (*Plan, error) {
	// Validate and sanitize the file path.
	validatedPath, err := validation.ValidateFilePathAllowAbsolute(filePath)
	if err != nil {
		return nil, &errors.ParseError{
			FilePath: filePath,
			Message:  "invalid file path",
			Err:      err,
		}
	}

	// Validate file exists and is a regular file.
	if err := validation.ValidateFileExists(validatedPath); err != nil {
		return nil, &errors.ParseError{
			FilePath: validatedPath,
			Message:  "file validation failed",
			Err:      err,
		}
	}

	// Validate file size before reading.
	if err := validation.ValidateFileSize(validatedPath, validation.DefaultMaxPlanFileSize); err != nil {
		return nil, &errors.ParseError{
			FilePath: validatedPath,
			Message:  "file size validation failed",
			Err:      err,
		}
	}

	// Validate file extension.
	if err := validation.ValidateJSONFile(validatedPath); err != nil {
		return nil, &errors.ParseError{
			FilePath: validatedPath,
			Message:  "file extension validation failed",
			Err:      err,
		}
	}

	// Get file info to check size.
	info, err := os.Stat(validatedPath)
	if err != nil {
		return nil, fmt.Errorf("failed to stat file: %w", err)
	}

	// Use streaming parser for large files, standard parser for small files.
	if info.Size() > StreamingThreshold {
		return parsePlanFileStreaming(validatedPath)
	}

	// For smaller files, use the standard approach (more efficient).
	return parsePlanFileStandard(validatedPath)
}

// parsePlanFileStandard parses a plan file using the standard approach (read all + unmarshal).
// This is more efficient for smaller files.
func parsePlanFileStandard(filePath string) (*Plan, error) {
	data, err := os.ReadFile(filePath)
	if err != nil {
		return nil, &errors.ParseError{
			FilePath: filePath,
			Message:  "failed to read plan file",
			Err:      err,
		}
	}

	return ParsePlanJSON(data)
}

// parsePlanFileStreaming parses a plan file using a streaming JSON decoder.
// This is more memory-efficient for large files.
func parsePlanFileStreaming(filePath string) (*Plan, error) {
	file, err := os.Open(filePath)
	if err != nil {
		return nil, &errors.ParseError{
			FilePath: filePath,
			Message:  "failed to open plan file",
			Err:      err,
		}
	}
	defer file.Close()

	decoder := json.NewDecoder(file)

	var plan Plan
	if err := decoder.Decode(&plan); err != nil {
		if err == io.EOF {
			return nil, &errors.ParseError{
				FilePath: filePath,
				Message:  "plan file is empty",
			}
		}
		return nil, &errors.ParseError{
			FilePath: filePath,
			Message:  "failed to decode plan JSON",
			Err:      err,
		}
	}

	// Validate plan format.
	if err := ValidatePlan(&plan); err != nil {
		return nil, fmt.Errorf("invalid plan format: %w", err)
	}

	return &plan, nil
}
