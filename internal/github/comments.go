// Package github provides GitHub API integration for posting PR comments.
package github

import (
	"context"
	"fmt"
	"strings"

	"github.com/google/go-github/v60/github"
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
func (s *CommentService) CreateComment(ctx context.Context, prNumber int, body string) (*github.IssueComment, error) {
	if prNumber <= 0 {
		return nil, fmt.Errorf("invalid PR number: %d", prNumber)
	}
	if body == "" {
		return nil, fmt.Errorf("comment body cannot be empty")
	}

	// Ensure marker is in the body.
	if !strings.Contains(body, CommentMarker) {
		body = CommentMarker + "\n\n" + body
	}

	comment := &github.IssueComment{
		Body: github.String(body),
	}

	comment, _, err := s.client.GetClient().Issues.CreateComment(
		ctx,
		s.client.GetOwner(),
		s.client.GetRepo(),
		prNumber,
		comment,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to create comment: %w", err)
	}

	return comment, nil
}

// FindExistingComment finds an existing terraquote comment on a pull request.
// It searches through all comments on the PR and returns the first one that
// contains the CommentMarker.
//
// Returns the comment if found, nil if not found, and any error.
func (s *CommentService) FindExistingComment(ctx context.Context, prNumber int) (*github.IssueComment, error) {
	if prNumber <= 0 {
		return nil, fmt.Errorf("invalid PR number: %d", prNumber)
	}

	// List all comments on the PR.
	comments, _, err := s.client.GetClient().Issues.ListComments(
		ctx,
		s.client.GetOwner(),
		s.client.GetRepo(),
		prNumber,
		&github.IssueListCommentsOptions{
			Sort:      github.String("created"),
			Direction: github.String("asc"),
		},
	)
	if err != nil {
		return nil, fmt.Errorf("failed to list comments: %w", err)
	}

	// Find comment with marker.
	for _, comment := range comments {
		if comment.Body != nil && strings.Contains(*comment.Body, CommentMarker) {
			return comment, nil
		}
	}

	return nil, nil // Not found, but no error
}

// UpdateComment updates an existing comment on a pull request.
// The comment body should include the CommentMarker.
//
// Returns the updated comment and any error.
func (s *CommentService) UpdateComment(ctx context.Context, commentID int64, body string) (*github.IssueComment, error) {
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

	comment := &github.IssueComment{
		Body: github.String(body),
	}

	comment, _, err := s.client.GetClient().Issues.EditComment(
		ctx,
		s.client.GetOwner(),
		s.client.GetRepo(),
		commentID,
		comment,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to update comment: %w", err)
	}

	return comment, nil
}

// CreateOrUpdateComment creates a new comment or updates an existing one.
// It first tries to find an existing comment. If found, it updates it.
// Otherwise, it creates a new comment.
//
// Returns the comment (created or updated) and any error.
func (s *CommentService) CreateOrUpdateComment(ctx context.Context, prNumber int, body string) (*github.IssueComment, error) {
	// Try to find existing comment.
	existing, err := s.FindExistingComment(ctx, prNumber)
	if err != nil {
		return nil, fmt.Errorf("failed to find existing comment: %w", err)
	}

	if existing != nil && existing.ID != nil {
		// Update existing comment.
		return s.UpdateComment(ctx, *existing.ID, body)
	}

	// Create new comment.
	return s.CreateComment(ctx, prNumber, body)
}
