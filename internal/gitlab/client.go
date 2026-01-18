// Package gitlab provides GitLab API integration for posting MR comments.
package gitlab

import (
	"context"
	"fmt"
	"os"
	"strings"

	"github.com/xanzy/go-gitlab"
)

// Client wraps the GitLab API client for MR comment operations.
type Client struct {
	// client is the underlying GitLab API client.
	// TODO: Migrate from github.com/xanzy/go-gitlab to gitlab.com/gitlab-org/api/client-go
	// See: https://gitlab.com/gitlab-org/api/client-go
	//nolint:staticcheck // SA1019: gitlab.Client is deprecated, but migration requires extensive changes
	client *gitlab.Client

	// projectID is the GitLab project ID (can be numeric or path).
	projectID string

	// baseURL is the GitLab base URL (for self-hosted instances).
	baseURL string
}

// Config holds configuration for the GitLab client.
type Config struct {
	// Token is the GitLab personal access token or CI_JOB_TOKEN.
	// Required for authenticated API access.
	Token string

	// ProjectID is the GitLab project ID (can be numeric or path like "owner/repo").
	// Can be extracted from CI_PROJECT_ID or CI_PROJECT_PATH environment variables.
	ProjectID string

	// BaseURL is the GitLab base URL (for self-hosted instances).
	// Defaults to https://gitlab.com if not provided.
	BaseURL string
}

// NewClient creates a new GitLab API client for MR comment operations.
// The client requires a token for authentication. ProjectID can be
// provided directly or extracted from CI_PROJECT_ID or CI_PROJECT_PATH
// environment variables.
//
// Returns an error if token is not provided or if projectID cannot be determined.
func NewClient(ctx context.Context, cfg Config) (*Client, error) {
	if cfg.Token == "" {
		return nil, fmt.Errorf("GitLab token is required")
	}

	projectID := cfg.ProjectID
	if projectID == "" {
		// Try CI_PROJECT_ID first (numeric).
		if id := os.Getenv("CI_PROJECT_ID"); id != "" {
			projectID = id
		} else if path := os.Getenv("CI_PROJECT_PATH"); path != "" {
			// Use project path (e.g., "owner/repo").
			projectID = path
		}
	}

	if projectID == "" {
		return nil, fmt.Errorf("project ID is required (set ProjectID or CI_PROJECT_ID/CI_PROJECT_PATH)")
	}

	baseURL := cfg.BaseURL
	if baseURL == "" {
		// Try CI_SERVER_URL for self-hosted instances.
		if url := os.Getenv("CI_SERVER_URL"); url != "" {
			baseURL = url
		} else {
			baseURL = "https://gitlab.com"
		}
	}

	// Create authenticated GitLab client.
	// TODO: Migrate from github.com/xanzy/go-gitlab to gitlab.com/gitlab-org/api/client-go
	// See: https://gitlab.com/gitlab-org/api/client-go
	//nolint:staticcheck // SA1019: gitlab.NewClient is deprecated, but migration requires extensive changes
	client, err := gitlab.NewClient(cfg.Token, gitlab.WithBaseURL(baseURL))
	if err != nil {
		return nil, fmt.Errorf("failed to create GitLab client: %w", err)
	}

	return &Client{
		client:    client,
		projectID: projectID,
		baseURL:   baseURL,
	}, nil
}

// GetProjectID returns the project ID.
func (c *Client) GetProjectID() string {
	return c.projectID
}

// GetBaseURL returns the base URL.
func (c *Client) GetBaseURL() string {
	return c.baseURL
}

// GetClient returns the underlying GitLab API client.
// This provides direct access to the go-gitlab client for advanced use cases.
//
// TODO: Migrate from github.com/xanzy/go-gitlab to gitlab.com/gitlab-org/api/client-go
// See: https://gitlab.com/gitlab-org/api/client-go
//
//nolint:staticcheck // SA1019: gitlab.Client is deprecated, but migration requires extensive changes
func (c *Client) GetClient() *gitlab.Client {
	return c.client
}

// ParseProjectPath parses a project path string in the format "owner/repo"
// and returns the owner and repo components.
func ParseProjectPath(path string) (owner, repo string, err error) {
	parts := strings.Split(path, "/")
	if len(parts) != 2 {
		return "", "", fmt.Errorf("invalid project path format: expected 'owner/repo', got '%s'", path)
	}
	return strings.TrimSpace(parts[0]), strings.TrimSpace(parts[1]), nil
}
