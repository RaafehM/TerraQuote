//go:build unit
// +build unit

package validation_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/raafeh/terraquote/internal/validation"
)

func TestValidateFilePath(t *testing.T) {
	tests := []struct {
		name    string
		path    string
		wantErr bool
	}{
		{
			name:    "valid relative path",
			path:    "test/file.json",
			wantErr: false,
		},
		{
			name:    "path with directory traversal",
			path:    "../../etc/passwd",
			wantErr: true,
		},
		{
			name:    "absolute path",
			path:    "/absolute/path",
			wantErr: true,
		},
		{
			name:    "empty path",
			path:    "",
			wantErr: true,
		},
		{
			name:    "path with cleaned traversal",
			path:    "test/../file.json",
			wantErr: false, // filepath.Clean resolves this to "file.json" which is valid
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := validation.ValidateFilePath(tt.path)
			if (err != nil) != tt.wantErr {
				t.Errorf("validation.ValidateFilePath() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestValidateFilePathAllowAbsolute(t *testing.T) {
	tests := []struct {
		name    string
		path    string
		wantErr bool
	}{
		{
			name:    "valid relative path",
			path:    "test/file.json",
			wantErr: false,
		},
		{
			name:    "valid absolute path",
			path:    "/absolute/path",
			wantErr: false,
		},
		{
			name:    "path with directory traversal",
			path:    "../../etc/passwd",
			wantErr: true,
		},
		{
			name:    "empty path",
			path:    "",
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := validation.ValidateFilePathAllowAbsolute(tt.path)
			if (err != nil) != tt.wantErr {
				t.Errorf("validation.ValidateFilePathAllowAbsolute() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestValidatePathInBase(t *testing.T) {
	tmpDir := t.TempDir()
	baseDir := filepath.Join(tmpDir, "base")
	os.MkdirAll(baseDir, 0755)

	// Create a file within the base directory for testing
	testFile := filepath.Join(baseDir, "subdir", "file.json")
	os.MkdirAll(filepath.Dir(testFile), 0755)
	os.WriteFile(testFile, []byte("test"), 0644)

	tests := []struct {
		name    string
		path    string
		baseDir string
		wantErr bool
	}{
		{
			name:    "path within base",
			path:    filepath.Join(baseDir, "subdir", "file.json"),
			baseDir: baseDir,
			wantErr: false,
		},
		{
			name:    "path outside base",
			path:    "../../../etc/passwd",
			baseDir: baseDir,
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := validation.ValidatePathInBase(tt.path, tt.baseDir)
			if (err != nil) != tt.wantErr {
				t.Errorf("validation.ValidatePathInBase() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}
