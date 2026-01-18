//go:build unit
// +build unit

package validation_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/raafeh/terraquote/internal/validation"
)

func TestValidateFileSize(t *testing.T) {
	tmpDir := t.TempDir()
	testFile := filepath.Join(tmpDir, "test.txt")

	// Create a test file with known size.
	data := make([]byte, 1024) // 1KB
	os.WriteFile(testFile, data, 0644)

	tests := []struct {
		name    string
		path    string
		maxSize int64
		wantErr bool
	}{
		{
			name:    "file within limit",
			path:    testFile,
			maxSize: 2048,
			wantErr: false,
		},
		{
			name:    "file exceeds limit",
			path:    testFile,
			maxSize: 512,
			wantErr: true,
		},
		{
			name:    "invalid max size",
			path:    testFile,
			maxSize: 0,
			wantErr: true,
		},
		{
			name:    "nonexistent file",
			path:    "/nonexistent/file",
			maxSize: 1024,
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validation.ValidateFileSize(tt.path, tt.maxSize)
			if (err != nil) != tt.wantErr {
				t.Errorf("validation.ValidateFileSize() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}
