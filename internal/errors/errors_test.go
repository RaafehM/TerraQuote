package errors

import (
	"errors"
	"testing"
)

func TestValidationError(t *testing.T) {
	err := &ValidationError{
		Field:   "instance_type",
		Value:   "",
		Message: "cannot be empty",
	}

	if err.Error() == "" {
		t.Error("ValidationError.Error() returned empty string")
	}

	if !IsValidationError(err) {
		t.Error("IsValidationError() returned false for ValidationError")
	}

	if errors.Unwrap(err) != ErrValidation {
		t.Error("ValidationError.Unwrap() did not return ErrValidation")
	}
}

func TestParseError(t *testing.T) {
	err := &ParseError{
		FilePath: "test.tf",
		Line:     10,
		Column:   5,
		Message:  "unexpected token",
	}

	if err.Error() == "" {
		t.Error("ParseError.Error() returned empty string")
	}

	if !IsParseError(err) {
		t.Error("IsParseError() returned false for ParseError")
	}

	if errors.Unwrap(err) != ErrParse {
		t.Error("ParseError.Unwrap() did not return ErrParse")
	}
}

func TestPricingError(t *testing.T) {
	err := &PricingError{
		Provider: "aws",
		Service:  "ec2",
		SKU:      "t3.medium",
		Region:   "us-east-1",
		Message:  "price not found",
	}

	if err.Error() == "" {
		t.Error("PricingError.Error() returned empty string")
	}

	if !IsPricingError(err) {
		t.Error("IsPricingError() returned false for PricingError")
	}
}

func TestConfigError(t *testing.T) {
	err := &ConfigError{
		FilePath: "config.yml",
		Section:  "thresholds",
		Key:      "monthly_increase",
		Message:  "must be positive",
	}

	if err.Error() == "" {
		t.Error("ConfigError.Error() returned empty string")
	}

	if !IsConfigError(err) {
		t.Error("IsConfigError() returned false for ConfigError")
	}
}

func TestWithFilePath(t *testing.T) {
	originalErr := errors.New("test error")
	wrapped := WithFilePath(originalErr, "test.tf")

	if wrapped == nil {
		t.Error("WithFilePath() returned nil")
	}

	// Test with ParseError.
	parseErr := &ParseError{Message: "parse error"}
	wrappedParse := WithFilePath(parseErr, "test.tf")
	if parseErr, ok := wrappedParse.(*ParseError); ok {
		if parseErr.FilePath != "test.tf" {
			t.Errorf("WithFilePath() did not set FilePath correctly: got %s", parseErr.FilePath)
		}
	}
}

func TestWithLineNumber(t *testing.T) {
	originalErr := errors.New("test error")
	wrapped := WithLineNumber(originalErr, 10)

	if wrapped == nil {
		t.Error("WithLineNumber() returned nil")
	}

	// Test with ParseError.
	parseErr := &ParseError{Message: "parse error"}
	wrappedParse := WithLineNumber(parseErr, 10)
	if parseErr, ok := wrappedParse.(*ParseError); ok {
		if parseErr.Line != 10 {
			t.Errorf("WithLineNumber() did not set Line correctly: got %d", parseErr.Line)
		}
	}
}
