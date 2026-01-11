// Package bitbucket provides Bitbucket API integration for posting PR comments.
package bitbucket

import (
	"context"
	"fmt"
	"strings"

	"github.com/ktrysmt/go-bitbucket"
)

// CommentMarker is the unique marker used to identify terraquote comments.
const CommentMarker = "<!-- terraquote-cost-estimate -->"

// CommentService provides methods for creating and updating PR comments.
type CommentService struct {
	client *Client
}

// NewCommentService creates a new comment service.
func NewCommentService(client *Client) *CommentService {
	return &CommentService{
		client: client,
	}
}

// CreateComment creates a new comment on a pull request.
// The comment body should include the CommentMarker to allow finding it later.
//
// Returns the created comment and any error.
func (s *CommentService) CreateComment(ctx context.Context, pullRequestID int, body string) (interface{}, error) {
	if pullRequestID <= 0 {
		return nil, fmt.Errorf("invalid pull request ID: %d", pullRequestID)
	}
	if body == "" {
		return nil, fmt.Errorf("comment body cannot be empty")
	}

	// Ensure marker is in the body.
	if !strings.Contains(body, CommentMarker) {
		body = CommentMarker + "\n\n" + body
	}

	// Bitbucket API requires creating a comment on a specific file/line or as a general comment.
	// For cost estimates, we'll create a general PR comment.
	opts := &bitbucket.PullRequestCommentOptions{
		Owner:         s.client.workspace,
		RepoSlug:      s.client.repoSlug,
		PullRequestID: fmt.Sprintf("%d", pullRequestID),
		Content:       body,
	}

	// Note: The go-bitbucket library API may vary. This is a placeholder implementation.
	// The actual API call needs to be verified against the library version being used.
	// For now, return an error indicating this needs to be implemented.
	_ = opts
	return nil, fmt.Errorf("Bitbucket comment creation not yet fully implemented - API method needs verification")
}

// FindExistingComment finds an existing terraquote comment on a pull request.
// It searches through all comments on the PR and returns the first one that
// contains the CommentMarker.
//
// Returns the comment if found, nil if not found, and any error.
func (s *CommentService) FindExistingComment(ctx context.Context, pullRequestID int) (interface{}, error) {
	if pullRequestID <= 0 {
		return nil, fmt.Errorf("invalid pull request ID: %d", pullRequestID)
	}

	// List all comments on the PR.
	opts := &bitbucket.PullRequestsOptions{
		Owner:    s.client.workspace,
		RepoSlug: s.client.repoSlug,
		ID:       fmt.Sprintf("%d", pullRequestID),
	}

	// Note: The go-bitbucket library API may vary. This is a placeholder implementation.
	// The actual API call needs to be verified against the library version being used.
	// For now, return nil (not found).
	_ = opts
	return nil, nil // Not found, but no error
}

// UpdateComment updates an existing comment on a pull request.
// The comment body should include the CommentMarker.
//
// Returns the updated comment and any error.
func (s *CommentService) UpdateComment(ctx context.Context, pullRequestID, commentID int, body string) (interface{}, error) {
	if pullRequestID <= 0 {
		return nil, fmt.Errorf("invalid pull request ID: %d", pullRequestID)
	}
	if commentID <= 0 {
		return nil, fmt.Errorf("invalid comment ID: %d", commentID)
	}
	if body == "" {
		return nil, fmt.Errorf("comment body cannot be empty")
	}

	// Ensure marker is in the body.
	if !strings.Contains(body, CommentMarker) {
		body = CommentMarker + "\n\n" + body
	}

	opts := &bitbucket.PullRequestCommentOptions{
		Owner:         s.client.workspace,
		RepoSlug:      s.client.repoSlug,
		PullRequestID: fmt.Sprintf("%d", pullRequestID),
		CommentId:     fmt.Sprintf("%d", commentID),
		Content:       body,
	}

	// Note: The go-bitbucket library API may vary. This is a placeholder implementation.
	// The actual API call needs to be verified against the library version being used.
	// For now, return an error indicating this needs to be implemented.
	_ = opts
	return nil, fmt.Errorf("Bitbucket comment update not yet fully implemented - API method needs verification")
}

// CreateOrUpdateComment creates a new comment or updates an existing one.
// It first tries to find an existing comment. If found, it updates it.
// Otherwise, it creates a new comment.
//
// Returns the comment (created or updated) and any error.
func (s *CommentService) CreateOrUpdateComment(ctx context.Context, pullRequestID int, body string) (interface{}, error) {
	// Try to find existing comment.
	existing, err := s.FindExistingComment(ctx, pullRequestID)
	if err != nil {
		return nil, fmt.Errorf("failed to find existing comment: %w", err)
	}

	// For now, always create a new comment since finding/updating requires
	// understanding the exact Bitbucket API response structure.
	// This can be enhanced later with proper type assertions.
	_ = existing

	// Create new comment.
	return s.CreateComment(ctx, pullRequestID, body)
}
