//go:build unit
// +build unit

package gitlab_test

import (
	"context"
	"os"
	"testing"

	"github.com/raafeh/terraquote/internal/gitlab"
)

func TestParseProjectPath(t *testing.T) {
	tests := []struct {
		name        string
		path        string
		wantOwner   string
		wantRepo    string
		wantErr     bool
		errContains string
	}{
		{
			name:      "valid path",
			path:      "owner/repo",
			wantOwner: "owner",
			wantRepo:  "repo",
			wantErr:   false,
		},
		{
			name:      "valid path with spaces",
			path:      "  owner  /  repo  ",
			wantOwner: "owner",
			wantRepo:  "repo",
			wantErr:   false,
		},
		{
			name:        "invalid format - no slash",
			path:        "owner-repo",
			wantErr:     true,
			errContains: "invalid project path format",
		},
		{
			name:        "invalid format - multiple slashes",
			path:        "owner/repo/extra",
			wantErr:     true,
			errContains: "invalid project path format",
		},
		{
			name:        "empty string",
			path:        "",
			wantErr:     true,
			errContains: "invalid project path format",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			owner, repo, err := gitlab.ParseProjectPath(tt.path)
			if (err != nil) != tt.wantErr {
				t.Errorf("gitlab.ParseProjectPath() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if tt.wantErr {
				if err != nil && tt.errContains != "" && !contains(err.Error(), tt.errContains) {
					t.Errorf("gitlab.ParseProjectPath() error = %v, want error containing %v", err, tt.errContains)
				}
				return
			}
			if owner != tt.wantOwner {
				t.Errorf("gitlab.ParseProjectPath() owner = %v, want %v", owner, tt.wantOwner)
			}
			if repo != tt.wantRepo {
				t.Errorf("gitlab.ParseProjectPath() repo = %v, want %v", repo, tt.wantRepo)
			}
		})
	}
}

func TestNewClient(t *testing.T) {
	// Save original env vars
	originalProjectID := os.Getenv("CI_PROJECT_ID")
	originalProjectPath := os.Getenv("CI_PROJECT_PATH")
	originalServerURL := os.Getenv("CI_SERVER_URL")
	defer func() {
		if originalProjectID != "" {
			os.Setenv("CI_PROJECT_ID", originalProjectID)
		} else {
			os.Unsetenv("CI_PROJECT_ID")
		}
		if originalProjectPath != "" {
			os.Setenv("CI_PROJECT_PATH", originalProjectPath)
		} else {
			os.Unsetenv("CI_PROJECT_PATH")
		}
		if originalServerURL != "" {
			os.Setenv("CI_SERVER_URL", originalServerURL)
		} else {
			os.Unsetenv("CI_SERVER_URL")
		}
	}()

	tests := []struct {
		name        string
		cfg         gitlab.Config
		setEnv      map[string]string
		wantErr     bool
		errContains string
	}{
		{
			name: "valid config with project ID",
			cfg: gitlab.Config{
				Token:     "test-token",
				ProjectID: "123",
			},
			wantErr: false,
		},
		{
			name: "valid config with project path",
			cfg: gitlab.Config{
				Token:     "test-token",
				ProjectID: "owner/repo",
			},
			wantErr: false,
		},
		{
			name: "valid config with base URL",
			cfg: gitlab.Config{
				Token:     "test-token",
				ProjectID: "123",
				BaseURL:   "https://gitlab.example.com",
			},
			wantErr: false,
		},
		{
			name: "missing token",
			cfg: gitlab.Config{
				ProjectID: "123",
			},
			wantErr:     true,
			errContains: "token is required",
		},
		{
			name: "missing project ID - use env var",
			cfg: gitlab.Config{
				Token: "test-token",
			},
			setEnv: map[string]string{
				"CI_PROJECT_ID": "456",
			},
			wantErr: false,
		},
		{
			name: "missing project ID - use CI_PROJECT_PATH",
			cfg: gitlab.Config{
				Token: "test-token",
			},
			setEnv: map[string]string{
				"CI_PROJECT_PATH": "owner/repo",
			},
			wantErr: false,
		},
		{
			name: "missing project ID - no env vars",
			cfg: gitlab.Config{
				Token: "test-token",
			},
			wantErr:     true,
			errContains: "project ID is required",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Clear env vars
			os.Unsetenv("CI_PROJECT_ID")
			os.Unsetenv("CI_PROJECT_PATH")
			os.Unsetenv("CI_SERVER_URL")

			// Set test env vars
			if tt.setEnv != nil {
				for k, v := range tt.setEnv {
					os.Setenv(k, v)
				}
			}

			ctx := context.Background()
			client, err := gitlab.NewClient(ctx, tt.cfg)
			if (err != nil) != tt.wantErr {
				t.Errorf("gitlab.NewClient() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if tt.wantErr {
				if err != nil && tt.errContains != "" && !contains(err.Error(), tt.errContains) {
					t.Errorf("gitlab.NewClient() error = %v, want error containing %v", err, tt.errContains)
				}
				return
			}
			if client == nil {
				t.Error("gitlab.NewClient() returned nil client")
				return
			}
			if client.GetClient() == nil {
				t.Error("gitlab.NewClient() returned nil underlying client")
			}
		})
	}
}

func TestClientGetters(t *testing.T) {
	ctx := context.Background()
	cfg := gitlab.Config{
		Token:     "test-token",
		ProjectID: "test-project",
		BaseURL:   "https://gitlab.example.com",
	}

	client, err := gitlab.NewClient(ctx, cfg)
	if err != nil {
		t.Fatalf("gitlab.NewClient() error = %v", err)
	}

	if client.GetProjectID() != "test-project" {
		t.Errorf("GetProjectID() = %v, want test-project", client.GetProjectID())
	}

	if client.GetBaseURL() != "https://gitlab.example.com" {
		t.Errorf("GetBaseURL() = %v, want https://gitlab.example.com", client.GetBaseURL())
	}

	if client.GetClient() == nil {
		t.Error("GetClient() returned nil")
	}
}

// contains checks if a string contains a substring (case-sensitive).
func contains(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || len(substr) == 0 || containsHelper(s, substr))
}

func containsHelper(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}
