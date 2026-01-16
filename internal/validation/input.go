package validation

import (
	"errors"
	"fmt"
	"path/filepath"
	"strings"
)

var (
	// ErrEmptyInput indicates that required input is empty.
	ErrEmptyInput = errors.New("input is empty")

	// ErrInvalidExtension indicates that a file has an invalid extension.
	ErrInvalidExtension = errors.New("invalid file extension")
)

// ValidateNotEmpty checks if a string is not empty.
func ValidateNotEmpty(value, fieldName string) error {
	if strings.TrimSpace(value) == "" {
		return fmt.Errorf("%w: %s cannot be empty", ErrEmptyInput, fieldName)
	}
	return nil
}

// ValidateFileExtension checks if a file has one of the allowed extensions.
func ValidateFileExtension(path string, allowedExtensions []string) error {
	ext := strings.ToLower(filepath.Ext(path))
	if ext == "" {
		return fmt.Errorf("%w: file has no extension: %s", ErrInvalidExtension, path)
	}

	// Remove the leading dot from the extension.
	ext = strings.TrimPrefix(ext, ".")

	for _, allowed := range allowedExtensions {
		// Normalize allowed extensions (remove leading dot if present).
		allowed = strings.ToLower(strings.TrimPrefix(allowed, "."))
		if ext == allowed {
			return nil
		}
	}

	return fmt.Errorf("%w: file %s has extension .%s, allowed extensions are: %s", ErrInvalidExtension, path, ext, strings.Join(allowedExtensions, ", "))
}

// ValidateJSONFile checks if a file has a .json extension.
func ValidateJSONFile(path string) error {
	return ValidateFileExtension(path, []string{".json", "json"})
}

// ValidateYAMLFile checks if a file has a .yaml or .yml extension.
func ValidateYAMLFile(path string) error {
	return ValidateFileExtension(path, []string{".yaml", ".yml", "yaml", "yml"})
}

// ValidateConfigFile checks if a file has a valid config file extension.
func ValidateConfigFile(path string) error {
	return ValidateFileExtension(path, []string{".yaml", ".yml", ".json", "yaml", "yml", "json"})
}
