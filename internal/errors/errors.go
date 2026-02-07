// Package errors provides custom error types with context for terraquote.
// These error types include additional context like file paths, line numbers,
// and operation details to help users diagnose issues.
package errors

import (
	"errors"
	"fmt"
)

var (
	// ErrValidation indicates a validation error.
	ErrValidation = errors.New("validation error")

	// ErrParse indicates a parsing error.
	ErrParse = errors.New("parse error")

	// ErrPricing indicates a pricing lookup error.
	ErrPricing = errors.New("pricing error")

	// ErrConfig indicates a configuration error.
	ErrConfig = errors.New("configuration error")
)

// ValidationError represents an input validation error with context.
type ValidationError struct {
	// Field is the name of the field that failed validation.
	Field string

	// Value is the value that failed validation.
	Value interface{}

	// Message describes why validation failed.
	Message string

	// FilePath is the path to the file being validated (if applicable).
	FilePath string
}

// Error implements the error interface.
func (e *ValidationError) Error() string {
	if e.FilePath != "" {
		return fmt.Sprintf("validation error in %s: field %s: %s (value: %v)", e.FilePath, e.Field, e.Message, e.Value)
	}
	return fmt.Sprintf("validation error: field %s: %s (value: %v)", e.Field, e.Message, e.Value)
}

// Unwrap returns the underlying error.
func (e *ValidationError) Unwrap() error {
	return ErrValidation
}

// ParseError represents a parsing error with file and line context.
type ParseError struct {
	// FilePath is the path to the file being parsed.
	FilePath string

	// Line is the line number where the error occurred (0 if unknown).
	Line int

	// Column is the column number where the error occurred (0 if unknown).
	Column int

	// Message describes the parsing error.
	Message string

	// Err is the underlying error.
	Err error
}

// Error implements the error interface.
func (e *ParseError) Error() string {
	msg := e.Message
	if e.Err != nil {
		msg = msg + ": " + e.Err.Error()
	}
	if e.Line > 0 {
		if e.Column > 0 {
			return fmt.Sprintf("parse error in %s at line %d, column %d: %s", e.FilePath, e.Line, e.Column, msg)
		}
		return fmt.Sprintf("parse error in %s at line %d: %s", e.FilePath, e.Line, msg)
	}
	return fmt.Sprintf("parse error in %s: %s", e.FilePath, msg)
}

// Unwrap returns the underlying error.
func (e *ParseError) Unwrap() error {
	if e.Err != nil {
		return e.Err
	}
	return ErrParse
}

// PricingError represents a pricing lookup error with context.
type PricingError struct {
	// Provider is the cloud provider (aws, azure, gcp).
	Provider string

	// Service is the service name.
	Service string

	// SKU is the SKU identifier.
	SKU string

	// Region is the region identifier.
	Region string

	// Message describes the pricing error.
	Message string

	// Err is the underlying error.
	Err error
}

// Error implements the error interface.
func (e *PricingError) Error() string {
	details := fmt.Sprintf("pricing error for %s/%s", e.Provider, e.Service)
	if e.SKU != "" {
		details += fmt.Sprintf(" SKU: %s", e.SKU)
	}
	if e.Region != "" {
		details += fmt.Sprintf(" region: %s", e.Region)
	}
	details += fmt.Sprintf(": %s", e.Message)
	if e.Err != nil {
		details += fmt.Sprintf(" (%v)", e.Err)
	}
	return details
}

// Unwrap returns the underlying error.
func (e *PricingError) Unwrap() error {
	if e.Err != nil {
		return e.Err
	}
	return ErrPricing
}

// ConfigError represents a configuration error with context.
type ConfigError struct {
	// FilePath is the path to the configuration file (if applicable).
	FilePath string

	// Section is the configuration section where the error occurred.
	Section string

	// Key is the configuration key that caused the error.
	Key string

	// Message describes the configuration error.
	Message string

	// Err is the underlying error.
	Err error
}

// Error implements the error interface.
func (e *ConfigError) Error() string {
	location := e.FilePath
	if location == "" {
		location = "configuration"
	}

	details := fmt.Sprintf("configuration error in %s", location)
	if e.Section != "" {
		details += fmt.Sprintf(" section %s", e.Section)
	}
	if e.Key != "" {
		details += fmt.Sprintf(" key %s", e.Key)
	}
	details += fmt.Sprintf(": %s", e.Message)
	if e.Err != nil {
		details += fmt.Sprintf(" (%v)", e.Err)
	}
	return details
}

// Unwrap returns the underlying error.
func (e *ConfigError) Unwrap() error {
	if e.Err != nil {
		return e.Err
	}
	return ErrConfig
}

// IsValidationError checks if an error is a ValidationError.
func IsValidationError(err error) bool {
	var validationErr *ValidationError
	return errors.As(err, &validationErr)
}

// IsParseError checks if an error is a ParseError.
func IsParseError(err error) bool {
	var parseErr *ParseError
	return errors.As(err, &parseErr)
}

// IsPricingError checks if an error is a PricingError.
func IsPricingError(err error) bool {
	var pricingErr *PricingError
	return errors.As(err, &pricingErr)
}

// IsConfigError checks if an error is a ConfigError.
func IsConfigError(err error) bool {
	var configErr *ConfigError
	return errors.As(err, &configErr)
}
