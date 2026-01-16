package errors

import (
	"fmt"
)

// WithFilePath adds a file path to an error.
func WithFilePath(err error, filePath string) error {
	if err == nil {
		return nil
	}

	// Try to add file path to existing error types.
	if parseErr, ok := err.(*ParseError); ok {
		parseErr.FilePath = filePath
		return parseErr
	}

	if configErr, ok := err.(*ConfigError); ok {
		configErr.FilePath = filePath
		return configErr
	}

	if validationErr, ok := err.(*ValidationError); ok {
		validationErr.FilePath = filePath
		return validationErr
	}

	// Wrap generic error with file path context.
	return fmt.Errorf("%s: %w", filePath, err)
}

// WithLineNumber adds a line number to an error.
func WithLineNumber(err error, line int) error {
	if err == nil {
		return nil
	}

	if parseErr, ok := err.(*ParseError); ok {
		parseErr.Line = line
		return parseErr
	}

	// For other error types, wrap with line number context.
	return fmt.Errorf("line %d: %w", line, err)
}

// WithLocation adds both line and column numbers to an error.
func WithLocation(err error, line, column int) error {
	if err == nil {
		return nil
	}

	if parseErr, ok := err.(*ParseError); ok {
		parseErr.Line = line
		parseErr.Column = column
		return parseErr
	}

	// For other error types, wrap with location context.
	return fmt.Errorf("line %d, column %d: %w", line, column, err)
}

// WithResource adds resource context to an error.
func WithResource(err error, resourceAddress string) error {
	if err == nil {
		return nil
	}

	return fmt.Errorf("resource %s: %w", resourceAddress, err)
}

// WithOperation adds operation context to an error.
func WithOperation(err error, operation string) error {
	if err == nil {
		return nil
	}

	return fmt.Errorf("operation %s: %w", operation, err)
}
