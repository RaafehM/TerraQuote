//go:build unit
// +build unit

package github_test

import (
	"context"
	"testing"

	"github.com/raafeh/terraquote/internal/github"
)

func TestParseRepository(t *testing.T) {
	tests := []struct {
		name        string
		repoString  string
		wantOwner   string
		wantRepo    string
		wantErr     bool
		errContains string
	}{
		{
			name:       "valid repository",
			repoString: "owner/repo",
			wantOwner:  "owner",
			wantRepo:   "repo",
			wantErr:    false,
		},
		{
			name:       "valid repository with spaces",
			repoString: "  owner  /  repo  ",
			wantOwner:  "owner",
			wantRepo:   "repo",
			wantErr:    false,
		},
		{
			name:        "invalid format - no slash",
			repoString:  "owner-repo",
			wantErr:     true,
			errContains: "invalid repository format",
		},
		{
			name:        "invalid format - multiple slashes",
			repoString:  "owner/repo/extra",
			wantErr:     true,
			errContains: "invalid repository format",
		},
		{
			name:        "empty string",
			repoString:  "",
			wantErr:     true,
			errContains: "invalid repository format",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			owner, repo, err := github.ParseRepository(tt.repoString)
			if (err != nil) != tt.wantErr {
				t.Errorf("github.ParseRepository() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if tt.wantErr {
				if err != nil && tt.errContains != "" && !contains(err.Error(), tt.errContains) {
					t.Errorf("github.ParseRepository() error = %v, want error containing %v", err, tt.errContains)
				}
				return
			}
			if owner != tt.wantOwner {
				t.Errorf("github.ParseRepository() owner = %v, want %v", owner, tt.wantOwner)
			}
			if repo != tt.wantRepo {
				t.Errorf("github.ParseRepository() repo = %v, want %v", repo, tt.wantRepo)
			}
		})
	}
}

func TestNewClient(t *testing.T) {
	tests := []struct {
		name        string
		cfg         github.Config
		wantErr     bool
		errContains string
	}{
		{
			name: "valid config",
			cfg: github.Config{
				Token: "test-token",
				Owner: "test-owner",
				Repo:  "test-repo",
			},
			wantErr: false,
		},
		{
			name: "missing token",
			cfg: github.Config{
				Owner: "test-owner",
				Repo:  "test-repo",
			},
			wantErr:     true,
			errContains: "token is required",
		},
		{
			name: "missing owner",
			cfg: github.Config{
				Token: "test-token",
				Repo:  "test-repo",
			},
			wantErr:     true,
			errContains: "owner and repo are required",
		},
		{
			name: "missing repo",
			cfg: github.Config{
				Token: "test-token",
				Owner: "test-owner",
			},
			wantErr:     true,
			errContains: "owner and repo are required",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx := context.Background()
			client, err := github.NewClient(ctx, tt.cfg)
			if (err != nil) != tt.wantErr {
				t.Errorf("github.NewClient() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if tt.wantErr {
				if err != nil && tt.errContains != "" && !contains(err.Error(), tt.errContains) {
					t.Errorf("github.NewClient() error = %v, want error containing %v", err, tt.errContains)
				}
				return
			}
			if client == nil {
				t.Error("github.NewClient() returned nil client")
				return
			}
			if client.GetOwner() != tt.cfg.Owner {
				t.Errorf("github.NewClient() owner = %v, want %v", client.GetOwner(), tt.cfg.Owner)
			}
			if client.GetRepo() != tt.cfg.Repo {
				t.Errorf("github.NewClient() repo = %v, want %v", client.GetRepo(), tt.cfg.Repo)
			}
			if client.GetClient() == nil {
				t.Error("github.NewClient() returned nil underlying client")
			}
		})
	}
}

func TestClientGetters(t *testing.T) {
	ctx := context.Background()
	cfg := github.Config{
		Token: "test-token",
		Owner: "test-owner",
		Repo:  "test-repo",
	}

	client, err := github.NewClient(ctx, cfg)
	if err != nil {
		t.Fatalf("github.NewClient() error = %v", err)
	}

	if client.GetOwner() != "test-owner" {
		t.Errorf("GetOwner() = %v, want test-owner", client.GetOwner())
	}

	if client.GetRepo() != "test-repo" {
		t.Errorf("GetRepo() = %v, want test-repo", client.GetRepo())
	}

	if client.GetClient() == nil {
		t.Error("GetClient() returned nil")
	}
}

// contains checks if a string contains a substring (case-sensitive).
func contains(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || substr == "" || containsHelper(s, substr))
}

func containsHelper(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}
