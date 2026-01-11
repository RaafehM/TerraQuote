// Package bitbucket provides Bitbucket API integration for posting PR comments.
package bitbucket

import (
	"context"
	"fmt"
	"os"
	"strings"

	"github.com/ktrysmt/go-bitbucket"
)

// Client wraps the Bitbucket API client for PR comment operations.
type Client struct {
	// client is the underlying Bitbucket API client.
	client *bitbucket.Client

	// workspace is the Bitbucket workspace (username or team).
	workspace string

	// repoSlug is the repository slug.
	repoSlug string
}

// Config holds configuration for the Bitbucket client.
type Config struct {
	// Token is the Bitbucket app password or OAuth token.
	// Required for authenticated API access.
	Token string

	// Username is the Bitbucket username (required for app password authentication).
	Username string

	// Workspace is the Bitbucket workspace (username or team).
	// Can be extracted from BITBUCKET_WORKSPACE environment variable.
	Workspace string

	// RepoSlug is the repository slug.
	// Can be extracted from BITBUCKET_REPO_SLUG environment variable.
	RepoSlug string
}

// NewClient creates a new Bitbucket API client for PR comment operations.
// The client requires a token and username for authentication. Workspace and RepoSlug
// can be provided directly or extracted from environment variables.
//
// Returns an error if token is not provided or if required values cannot be determined.
func NewClient(ctx context.Context, cfg Config) (*Client, error) {
	if cfg.Token == "" {
		return nil, fmt.Errorf("Bitbucket token is required")
	}

	username := cfg.Username
	if username == "" {
		username = os.Getenv("BITBUCKET_USERNAME")
	}

	if username == "" {
		return nil, fmt.Errorf("username is required (set Username or BITBUCKET_USERNAME)")
	}

	workspace := cfg.Workspace
	if workspace == "" {
		workspace = os.Getenv("BITBUCKET_WORKSPACE")
	}

	if workspace == "" {
		return nil, fmt.Errorf("workspace is required (set Workspace or BITBUCKET_WORKSPACE)")
	}

	repoSlug := cfg.RepoSlug
	if repoSlug == "" {
		repoSlug = os.Getenv("BITBUCKET_REPO_SLUG")
	}

	if repoSlug == "" {
		return nil, fmt.Errorf("repo slug is required (set RepoSlug or BITBUCKET_REPO_SLUG)")
	}

	// Create authenticated Bitbucket client.
	client, _ := bitbucket.NewBasicAuth(username, cfg.Token)

	return &Client{
		client:    client,
		workspace: workspace,
		repoSlug:  repoSlug,
	}, nil
}

// GetWorkspace returns the workspace name.
func (c *Client) GetWorkspace() string {
	return c.workspace
}

// GetRepoSlug returns the repository slug.
func (c *Client) GetRepoSlug() string {
	return c.repoSlug
}

// GetClient returns the underlying Bitbucket API client.
func (c *Client) GetClient() *bitbucket.Client {
	return c.client
}

// ParseRepository parses a repository string in the format "workspace/repo"
// and returns the workspace and repo components.
func ParseRepository(repoString string) (workspace, repo string, err error) {
	parts := strings.Split(repoString, "/")
	if len(parts) != 2 {
		return "", "", fmt.Errorf("invalid repository format: expected 'workspace/repo', got '%s'", repoString)
	}
	return strings.TrimSpace(parts[0]), strings.TrimSpace(parts[1]), nil
}
