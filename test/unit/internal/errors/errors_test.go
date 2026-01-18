//go:build unit
// +build unit

package errors_test

import (
	stderrors "errors"
	"testing"

	"github.com/raafeh/terraquote/internal/errors"
)

func TestValidationError(t *testing.T) {
	err := &errors.ValidationError{
		Field:   "instance_type",
		Value:   "",
		Message: "cannot be empty",
	}

	if err.Error() == "" {
		t.Error("errors.ValidationError.Error() returned empty string")
	}

	if !errors.IsValidationError(err) {
		t.Error("errors.IsValidationError() returned false for errors.ValidationError")
	}

	if stderrors.Unwrap(err) != errors.ErrValidation {
		t.Error("errors.ValidationError.Unwrap() did not return errors.ErrValidation")
	}
}

func TestParseError(t *testing.T) {
	err := &errors.ParseError{
		FilePath: "test.tf",
		Line:     10,
		Column:   5,
		Message:  "unexpected token",
	}

	if err.Error() == "" {
		t.Error("errors.ParseError.Error() returned empty string")
	}

	if !errors.IsParseError(err) {
		t.Error("errors.IsParseError() returned false for errors.ParseError")
	}

	if stderrors.Unwrap(err) != errors.ErrParse {
		t.Error("errors.ParseError.Unwrap() did not return errors.ErrParse")
	}
}

func TestPricingError(t *testing.T) {
	err := &errors.PricingError{
		Provider: "aws",
		Service:  "ec2",
		SKU:      "t3.medium",
		Region:   "us-east-1",
		Message:  "price not found",
	}

	if err.Error() == "" {
		t.Error("errors.PricingError.Error() returned empty string")
	}

	if !errors.IsPricingError(err) {
		t.Error("errors.IsPricingError() returned false for errors.PricingError")
	}
}

func TestConfigError(t *testing.T) {
	err := &errors.ConfigError{
		FilePath: "config.yml",
		Section:  "thresholds",
		Key:      "monthly_increase",
		Message:  "must be positive",
	}

	if err.Error() == "" {
		t.Error("errors.ConfigError.Error() returned empty string")
	}

	if !errors.IsConfigError(err) {
		t.Error("IsConfigError() returned false for errors.ConfigError")
	}
}

func TestWithFilePath(t *testing.T) {
	originalErr := stderrors.New("test error")
	wrapped := errors.WithFilePath(originalErr, "test.tf")

	if wrapped == nil {
		t.Error("WithFilePath() returned nil")
	}

	// Test with ParseError.
	parseErr := &errors.ParseError{Message: "parse error"}
	wrappedParse := errors.WithFilePath(parseErr, "test.tf")
	if parseErr, ok := wrappedParse.(*errors.ParseError); ok {
		if parseErr.FilePath != "test.tf" {
			t.Errorf("WithFilePath() did not set FilePath correctly: got %s", parseErr.FilePath)
		}
	}
}

func TestWithLineNumber(t *testing.T) {
	originalErr := stderrors.New("test error")
	wrapped := errors.WithLineNumber(originalErr, 10)

	if wrapped == nil {
		t.Error("WithLineNumber() returned nil")
	}

	// Test with ParseError.
	parseErr := &errors.ParseError{Message: "parse error"}
	wrappedParse := errors.WithLineNumber(parseErr, 10)
	if parseErr, ok := wrappedParse.(*errors.ParseError); ok {
		if parseErr.Line != 10 {
			t.Errorf("WithLineNumber() did not set Line correctly: got %d", parseErr.Line)
		}
	}
}
