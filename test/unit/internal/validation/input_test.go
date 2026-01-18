//go:build unit
// +build unit

package validation_test

import (
	"testing"

	"github.com/raafeh/terraquote/internal/validation"
)

func TestValidateNotEmpty(t *testing.T) {
	tests := []struct {
		name      string
		value     string
		fieldName string
		wantErr   bool
	}{
		{
			name:      "non-empty value",
			value:     "test",
			fieldName: "field",
			wantErr:   false,
		},
		{
			name:      "empty value",
			value:     "",
			fieldName: "field",
			wantErr:   true,
		},
		{
			name:      "whitespace only",
			value:     "   ",
			fieldName: "field",
			wantErr:   true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validation.ValidateNotEmpty(tt.value, tt.fieldName)
			if (err != nil) != tt.wantErr {
				t.Errorf("validation.ValidateNotEmpty() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestValidateFileExtension(t *testing.T) {
	tests := []struct {
		name              string
		path              string
		allowedExtensions []string
		wantErr           bool
	}{
		{
			name:              "valid json extension",
			path:              "test.json",
			allowedExtensions: []string{".json"},
			wantErr:           false,
		},
		{
			name:              "invalid extension",
			path:              "test.txt",
			allowedExtensions: []string{".json", ".yaml"},
			wantErr:           true,
		},
		{
			name:              "no extension",
			path:              "test",
			allowedExtensions: []string{".json"},
			wantErr:           true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validation.ValidateFileExtension(tt.path, tt.allowedExtensions)
			if (err != nil) != tt.wantErr {
				t.Errorf("validation.ValidateFileExtension() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}
