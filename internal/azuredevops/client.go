// Package azuredevops provides Azure DevOps API integration for posting PR comments.
package azuredevops

import (
	"context"
	"fmt"
	"os"
	"strings"

	"github.com/microsoft/azure-devops-go-api/azuredevops/v7"
	"github.com/microsoft/azure-devops-go-api/azuredevops/v7/git"
)

// Client wraps the Azure DevOps API client for PR comment operations.
type Client struct {
	// connection is the Azure DevOps connection.
	connection *azuredevops.Connection

	// organization is the Azure DevOps organization name.
	organization string

	// project is the Azure DevOps project name.
	project string

	// repositoryID is the Git repository ID.
	repositoryID string
}

// Config holds configuration for the Azure DevOps client.
type Config struct {
	// Token is the Azure DevOps personal access token or System.AccessToken.
	// Required for authenticated API access.
	Token string

	// Organization is the Azure DevOps organization name.
	// Can be extracted from SYSTEM_TEAMFOUNDATIONCOLLECTIONURI environment variable.
	Organization string

	// Project is the Azure DevOps project name.
	// Can be extracted from SYSTEM_TEAMPROJECT environment variable.
	Project string

	// RepositoryID is the Git repository ID.
	// Can be extracted from BUILD_REPOSITORY_ID environment variable.
	RepositoryID string

	// BaseURL is the Azure DevOps base URL (for Azure DevOps Server).
	// Defaults to https://dev.azure.com if not provided.
	BaseURL string
}

// NewClient creates a new Azure DevOps API client for PR comment operations.
// The client requires a token for authentication. Organization, Project, and RepositoryID
// can be provided directly or extracted from environment variables.
//
// Returns an error if token is not provided or if required values cannot be determined.
func NewClient(ctx context.Context, cfg Config) (*Client, error) {
	if cfg.Token == "" {
		return nil, fmt.Errorf("Azure DevOps token is required")
	}

	organization := cfg.Organization
	if organization == "" {
		// Try to extract from SYSTEM_TEAMFOUNDATIONCOLLECTIONURI
		if url := os.Getenv("SYSTEM_TEAMFOUNDATIONCOLLECTIONURI"); url != "" {
			// Extract organization from URL like https://dev.azure.com/{organization}/
			parts := strings.Split(strings.TrimSuffix(url, "/"), "/")
			if len(parts) > 0 {
				organization = parts[len(parts)-1]
			}
		}
	}

	if organization == "" {
		return nil, fmt.Errorf("organization is required (set Organization or SYSTEM_TEAMFOUNDATIONCOLLECTIONURI)")
	}

	project := cfg.Project
	if project == "" {
		project = os.Getenv("SYSTEM_TEAMPROJECT")
	}

	if project == "" {
		return nil, fmt.Errorf("project is required (set Project or SYSTEM_TEAMPROJECT)")
	}

	repositoryID := cfg.RepositoryID
	if repositoryID == "" {
		repositoryID = os.Getenv("BUILD_REPOSITORY_ID")
	}

	if repositoryID == "" {
		return nil, fmt.Errorf("repository ID is required (set RepositoryID or BUILD_REPOSITORY_ID)")
	}

	baseURL := cfg.BaseURL
	if baseURL == "" {
		// Try SYSTEM_TEAMFOUNDATIONCOLLECTIONURI for self-hosted
		if url := os.Getenv("SYSTEM_TEAMFOUNDATIONCOLLECTIONURI"); url != "" {
			baseURL = strings.TrimSuffix(url, "/")
		} else {
			baseURL = "https://dev.azure.com"
		}
	}

	// Create authenticated Azure DevOps connection.
	connection := azuredevops.NewPatConnection(baseURL, cfg.Token)

	return &Client{
		connection:   connection,
		organization: organization,
		project:      project,
		repositoryID: repositoryID,
	}, nil
}

// GetOrganization returns the organization name.
func (c *Client) GetOrganization() string {
	return c.organization
}

// GetProject returns the project name.
func (c *Client) GetProject() string {
	return c.project
}

// GetRepositoryID returns the repository ID.
func (c *Client) GetRepositoryID() string {
	return c.repositoryID
}

// GetConnection returns the underlying Azure DevOps connection.
func (c *Client) GetConnection() *azuredevops.Connection {
	return c.connection
}

// GetGitClient returns a Git API client.
func (c *Client) GetGitClient(ctx context.Context) (git.Client, error) {
	return git.NewClient(ctx, c.connection)
}
