// Package github provides GitHub API integration for posting PR comments.
// This package is separate from internal/pricing/storage/github.go which handles
// GitHub Releases storage. This package focuses on PR comment operations.
package github

import (
	"context"
	"fmt"
	"strings"

	"github.com/google/go-github/v60/github"
	"golang.org/x/oauth2"
)

// Client wraps the GitHub API client for PR comment operations.
type Client struct {
	// client is the underlying GitHub API client.
	client *github.Client

	// owner is the GitHub repository owner (username or organization).
	owner string

	// repo is the GitHub repository name.
	repo string
}

// Config holds configuration for the GitHub client.
type Config struct {
	// Token is the GitHub personal access token.
	// Required for authenticated API access.
	Token string

	// Owner is the GitHub repository owner (username or organization).
	// Can be extracted from GITHUB_REPOSITORY environment variable.
	Owner string

	// Repo is the GitHub repository name.
	// Can be extracted from GITHUB_REPOSITORY environment variable.
	Repo string
}

// NewClient creates a new GitHub API client for PR comment operations.
// The client requires a token for authentication. Owner and repo can be
// provided directly or extracted from the GITHUB_REPOSITORY environment variable
// (format: "owner/repo").
//
// Returns an error if token is not provided or if owner/repo cannot be determined.
func NewClient(ctx context.Context, cfg Config) (*Client, error) {
	if cfg.Token == "" {
		return nil, fmt.Errorf("GitHub token is required")
	}

	owner := cfg.Owner
	repo := cfg.Repo

	// If owner/repo not provided, try to extract from GITHUB_REPOSITORY format.
	if owner == "" || repo == "" {
		// This is a helper - actual parsing should be done by caller
		// but we provide a convenience method ParseRepository
		return nil, fmt.Errorf("owner and repo are required")
	}

	// Create authenticated GitHub client.
	ts := oauth2.StaticTokenSource(
		&oauth2.Token{AccessToken: cfg.Token},
	)
	tc := oauth2.NewClient(ctx, ts)
	client := github.NewClient(tc)

	return &Client{
		client: client,
		owner:  owner,
		repo:   repo,
	}, nil
}

// ParseRepository parses a repository string in the format "owner/repo"
// and returns the owner and repo components.
func ParseRepository(repoString string) (owner, repo string, err error) {
	parts := strings.Split(repoString, "/")
	if len(parts) != 2 {
		return "", "", fmt.Errorf("invalid repository format: expected 'owner/repo', got '%s'", repoString)
	}
	return strings.TrimSpace(parts[0]), strings.TrimSpace(parts[1]), nil
}

// GetOwner returns the repository owner.
func (c *Client) GetOwner() string {
	return c.owner
}

// GetRepo returns the repository name.
func (c *Client) GetRepo() string {
	return c.repo
}

// GetClient returns the underlying GitHub API client.
// This provides direct access to the go-github client for advanced use cases.
func (c *Client) GetClient() *github.Client {
	return c.client
}
