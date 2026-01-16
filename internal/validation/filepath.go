// Package validation provides input validation utilities for file paths, sizes, and general input.
package validation

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

var (
	// ErrInvalidPath indicates that a file path is invalid.
	ErrInvalidPath = errors.New("invalid file path")

	// ErrPathTraversal indicates that a path contains directory traversal attempts.
	ErrPathTraversal = errors.New("path contains directory traversal attempt")

	// ErrAbsolutePath indicates that an absolute path was provided where not allowed.
	ErrAbsolutePath = errors.New("absolute path not allowed")
)

// ValidateFilePath validates and sanitizes a file path.
// It prevents path traversal attacks and ensures the path is safe to use.
func ValidateFilePath(path string) (string, error) {
	if path == "" {
		return "", fmt.Errorf("%w: path is empty", ErrInvalidPath)
	}

	// Clean the path to remove any directory traversal attempts.
	cleaned := filepath.Clean(path)

	// Check for remaining directory traversal attempts.
	if strings.Contains(cleaned, "..") {
		return "", fmt.Errorf("%w: path contains '..'", ErrPathTraversal)
	}

	// Check for absolute paths (if not allowed in this context).
	if filepath.IsAbs(cleaned) {
		return "", fmt.Errorf("%w: absolute path not allowed: %s", ErrAbsolutePath, cleaned)
	}

	return cleaned, nil
}

// ValidateFilePathAllowAbsolute validates a file path but allows absolute paths.
// This is useful when absolute paths are acceptable (e.g., user-specified config files).
func ValidateFilePathAllowAbsolute(path string) (string, error) {
	if path == "" {
		return "", fmt.Errorf("%w: path is empty", ErrInvalidPath)
	}

	// Clean the path to remove any directory traversal attempts.
	cleaned := filepath.Clean(path)

	// Check for remaining directory traversal attempts.
	if strings.Contains(cleaned, "..") {
		return "", fmt.Errorf("%w: path contains '..'", ErrPathTraversal)
	}

	return cleaned, nil
}

// ValidatePathInBase ensures a path is within a base directory.
// This prevents access to files outside the allowed directory.
func ValidatePathInBase(path, baseDir string) (string, error) {
	cleaned, err := ValidateFilePathAllowAbsolute(path)
	if err != nil {
		return "", err
	}

	// Resolve the full path.
	fullPath, err := filepath.Abs(cleaned)
	if err != nil {
		return "", fmt.Errorf("failed to resolve absolute path: %w", err)
	}

	// Resolve the base directory.
	basePath, err := filepath.Abs(baseDir)
	if err != nil {
		return "", fmt.Errorf("failed to resolve base directory: %w", err)
	}

	// Check if the path is within the base directory.
	rel, err := filepath.Rel(basePath, fullPath)
	if err != nil {
		return "", fmt.Errorf("failed to compute relative path: %w", err)
	}

	// If the relative path starts with "..", it's outside the base directory.
	if strings.HasPrefix(rel, "..") {
		return "", fmt.Errorf("path %s is outside base directory %s", cleaned, baseDir)
	}

	return cleaned, nil
}

// ValidateFileExists checks if a file exists and is a regular file (not a directory).
func ValidateFileExists(path string) error {
	info, err := os.Stat(path)
	if err != nil {
		if os.IsNotExist(err) {
			return fmt.Errorf("file does not exist: %s", path)
		}
		return fmt.Errorf("failed to stat file: %w", err)
	}

	if info.IsDir() {
		return fmt.Errorf("path is a directory, not a file: %s", path)
	}

	return nil
}

// ValidateDirectoryExists checks if a directory exists and is actually a directory.
func ValidateDirectoryExists(path string) error {
	info, err := os.Stat(path)
	if err != nil {
		if os.IsNotExist(err) {
			return fmt.Errorf("directory does not exist: %s", path)
		}
		return fmt.Errorf("failed to stat directory: %w", err)
	}

	if !info.IsDir() {
		return fmt.Errorf("path is not a directory: %s", path)
	}

	return nil
}
