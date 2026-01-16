package validation

import (
	"errors"
	"fmt"
	"os"
)

var (
	// ErrFileTooLarge indicates that a file exceeds the maximum allowed size.
	ErrFileTooLarge = errors.New("file exceeds maximum size")

	// ErrInvalidFileSize indicates that the file size limit is invalid.
	ErrInvalidFileSize = errors.New("invalid file size limit")
)

const (
	// DefaultMaxPlanFileSize is the default maximum size for Terraform plan files (100MB).
	DefaultMaxPlanFileSize = 100 * 1024 * 1024

	// DefaultMaxConfigFileSize is the default maximum size for config files (10MB).
	DefaultMaxConfigFileSize = 10 * 1024 * 1024

	// DefaultMaxUsageFileSize is the default maximum size for usage profile files (1MB).
	DefaultMaxUsageFileSize = 1 * 1024 * 1024
)

// ValidateFileSize checks if a file's size is within the specified limit.
// It returns an error if the file is too large or if there's an issue reading the file.
func ValidateFileSize(path string, maxSize int64) error {
	if maxSize <= 0 {
		return fmt.Errorf("%w: maxSize must be positive, got %d", ErrInvalidFileSize, maxSize)
	}

	info, err := os.Stat(path)
	if err != nil {
		if os.IsNotExist(err) {
			return fmt.Errorf("file does not exist: %s", path)
		}
		return fmt.Errorf("failed to stat file: %w", err)
	}

	if info.Size() > maxSize {
		return fmt.Errorf("%w: file %s is %d bytes, exceeds limit of %d bytes", ErrFileTooLarge, path, info.Size(), maxSize)
	}

	return nil
}

// ValidateFileSizeBeforeRead checks the file size before reading it.
// This is a convenience function that validates the size and returns the file info.
func ValidateFileSizeBeforeRead(path string, maxSize int64) (os.FileInfo, error) {
	if err := ValidateFileSize(path, maxSize); err != nil {
		return nil, err
	}

	info, err := os.Stat(path)
	if err != nil {
		return nil, fmt.Errorf("failed to stat file: %w", err)
	}

	return info, nil
}
