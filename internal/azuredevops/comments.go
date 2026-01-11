// Package azuredevops provides Azure DevOps API integration for posting PR comments.
package azuredevops

import (
	"context"
	"fmt"
	"strings"

	"github.com/microsoft/azure-devops-go-api/azuredevops/v7/git"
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

// CreateComment creates a new comment thread on a pull request.
// The comment body should include the CommentMarker to allow finding it later.
//
// Returns the created comment thread and any error.
func (s *CommentService) CreateComment(ctx context.Context, pullRequestID int, body string) (*git.GitPullRequestCommentThread, error) {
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

	gitClient, err := s.client.GetGitClient(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get Git client: %w", err)
	}

	// Create a comment thread with a single comment.
	commentThread := &git.GitPullRequestCommentThread{
		Comments: &[]git.Comment{
			{
				Content: &body,
			},
		},
		Status: &git.CommentThreadStatusValues.Active,
	}

	thread, err := gitClient.CreateThread(
		ctx,
		git.CreateThreadArgs{
			RepositoryId:      &s.client.repositoryID,
			PullRequestId:     &pullRequestID,
			CommentThread:     commentThread,
			Project:           &s.client.project,
		},
	)
	if err != nil {
		return nil, fmt.Errorf("failed to create comment: %w", err)
	}

	return thread, nil
}

// FindExistingComment finds an existing terraquote comment thread on a pull request.
// It searches through all comment threads on the PR and returns the first one that
// contains the CommentMarker.
//
// Returns the comment thread if found, nil if not found, and any error.
func (s *CommentService) FindExistingComment(ctx context.Context, pullRequestID int) (*git.GitPullRequestCommentThread, error) {
	if pullRequestID <= 0 {
		return nil, fmt.Errorf("invalid pull request ID: %d", pullRequestID)
	}

	gitClient, err := s.client.GetGitClient(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get Git client: %w", err)
	}

	// List all comment threads on the PR.
	threads, err := gitClient.GetThreads(
		ctx,
		git.GetThreadsArgs{
			RepositoryId:  &s.client.repositoryID,
			PullRequestId: &pullRequestID,
			Project:       &s.client.project,
		},
	)
	if err != nil {
		return nil, fmt.Errorf("failed to list comment threads: %w", err)
	}

	// Find thread with marker.
	if threads != nil {
		for _, thread := range *threads {
			if thread.Comments != nil {
				for _, comment := range *thread.Comments {
					if comment.Content != nil && strings.Contains(*comment.Content, CommentMarker) {
						return &thread, nil
					}
				}
			}
		}
	}

	return nil, nil // Not found, but no error
}

// UpdateComment updates an existing comment thread on a pull request.
// It adds a new comment to the existing thread.
//
// Returns the updated comment thread and any error.
func (s *CommentService) UpdateComment(ctx context.Context, pullRequestID, threadID int, body string) (*git.GitPullRequestCommentThread, error) {
	if pullRequestID <= 0 {
		return nil, fmt.Errorf("invalid pull request ID: %d", pullRequestID)
	}
	if threadID <= 0 {
		return nil, fmt.Errorf("invalid thread ID: %d", threadID)
	}
	if body == "" {
		return nil, fmt.Errorf("comment body cannot be empty")
	}

	// Ensure marker is in the body.
	if !strings.Contains(body, CommentMarker) {
		body = CommentMarker + "\n\n" + body
	}

	gitClient, err := s.client.GetGitClient(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get Git client: %w", err)
	}

	// Add a new comment to the existing thread.
	comment := &git.Comment{
		Content: &body,
	}

	_, err = gitClient.CreateComment(
		ctx,
		git.CreateCommentArgs{
			RepositoryId:  &s.client.repositoryID,
			PullRequestId: &pullRequestID,
			ThreadId:      &threadID,
			Comment:       comment,
			Project:       &s.client.project,
		},
	)
	if err != nil {
		return nil, fmt.Errorf("failed to update comment: %w", err)
	}

	// Get the updated thread.
	thread, err := gitClient.GetPullRequestThread(
		ctx,
		git.GetPullRequestThreadArgs{
			RepositoryId:  &s.client.repositoryID,
			PullRequestId: &pullRequestID,
			ThreadId:      &threadID,
			Project:       &s.client.project,
		},
	)
	if err != nil {
		return nil, fmt.Errorf("failed to get updated thread: %w", err)
	}

	return thread, nil
}

// CreateOrUpdateComment creates a new comment thread or updates an existing one.
// It first tries to find an existing comment. If found, it updates it.
// Otherwise, it creates a new comment thread.
//
// Returns the comment thread (created or updated) and any error.
func (s *CommentService) CreateOrUpdateComment(ctx context.Context, pullRequestID int, body string) (*git.GitPullRequestCommentThread, error) {
	// Try to find existing comment.
	existing, err := s.FindExistingComment(ctx, pullRequestID)
	if err != nil {
		return nil, fmt.Errorf("failed to find existing comment: %w", err)
	}

	if existing != nil && existing.Id != nil {
		// Update existing comment thread.
		return s.UpdateComment(ctx, pullRequestID, *existing.Id, body)
	}

	// Create new comment thread.
	return s.CreateComment(ctx, pullRequestID, body)
}
