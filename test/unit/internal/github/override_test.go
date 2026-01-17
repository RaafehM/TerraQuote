//go:build unit
// +build unit

package github_test

import (
	"testing"

	"github.com/raafeh/terraquote/internal/github"
)

func TestOverrideService_CheckOverride(t *testing.T) {
	// This is a basic test structure.
	// Full integration tests would require mocking the GitHub API client.
	// For now, we test the logic functions that don't require API calls.

	t.Run("extractReason", func(t *testing.T) {
		service := &github.OverrideService{}

		tests := []struct {
			name    string
			comment string
			command string
			want    string
		}{
			{
				name:    "reason on same line",
				comment: "/cost-approve Required for Q4 launch",
				command: "/cost-approve",
				want:    "Required for Q4 launch",
			},
			{
				name:    "reason on next line",
				comment: "/cost-approve\nRequired for Q4 launch",
				command: "/cost-approve",
				want:    "Required for Q4 launch",
			},
			{
				name:    "no reason",
				comment: "/cost-approve",
				command: "/cost-approve",
				want:    "",
			},
		}

		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				got := service.ExtractReason(tt.comment, tt.command)
				if got != tt.want {
					t.Errorf("ExtractReason() = %q, want %q", got, tt.want)
				}
			})
		}
	})
}

// Note: Full tests for CheckOverride would require mocking the GitHub API client.
// These would be integration tests that use a test GitHub repository or mocks.
