// Package gitlab provides GitLab API integration for posting MR comments.
package gitlab

import (
	"context"
	"fmt"
	"strings"

	"github.com/xanzy/go-gitlab"
)

// CommentMarker is the unique marker used to identify terraquote comments.
const CommentMarker = "<!-- terraquote-cost-estimate -->"

// CommentService provides methods for creating and updating MR comments.
type CommentService struct {
	client *Client
}

// NewCommentService creates a new comment service.
func NewCommentService(client *Client) *CommentService {
	return &CommentService{
		client: client,
	}
}

// CreateComment creates a new comment on a merge request.
// The comment body should include the CommentMarker to allow finding it later.
//
// Returns the created comment and any error.
func (s *CommentService) CreateComment(ctx context.Context, mrIID int, body string) (*gitlab.Note, error) {
	if mrIID <= 0 {
		return nil, fmt.Errorf("invalid MR IID: %d", mrIID)
	}
	if body == "" {
		return nil, fmt.Errorf("comment body cannot be empty")
	}

	// Ensure marker is in the body.
	if !strings.Contains(body, CommentMarker) {
		body = CommentMarker + "\n\n" + body
	}

	note, _, err := s.client.GetClient().Notes.CreateMergeRequestNote(
		s.client.GetProjectID(),
		mrIID,
		&gitlab.CreateMergeRequestNoteOptions{
			// TODO: Migrate from github.com/xanzy/go-gitlab to gitlab.com/gitlab-org/api/client-go
			// Replace gitlab.String() with gitlab.Ptr() in new client
			//nolint:staticcheck // SA1019: gitlab.String is deprecated, use Ptr instead
			Body: gitlab.String(body),
		},
		gitlab.WithContext(ctx),
	)
	if err != nil {
		return nil, fmt.Errorf("failed to create comment: %w", err)
	}

	return note, nil
}

// FindExistingComment finds an existing terraquote comment on a merge request.
// It searches through all comments on the MR and returns the first one that
// contains the CommentMarker.
//
// Returns the comment if found, nil if not found, and any error.
func (s *CommentService) FindExistingComment(ctx context.Context, mrIID int) (*gitlab.Note, error) {
	if mrIID <= 0 {
		return nil, fmt.Errorf("invalid MR IID: %d", mrIID)
	}

	// List all comments on the MR.
	notes, _, err := s.client.GetClient().Notes.ListMergeRequestNotes(
		s.client.GetProjectID(),
		mrIID,
		&gitlab.ListMergeRequestNotesOptions{
			// TODO: Migrate from github.com/xanzy/go-gitlab to gitlab.com/gitlab-org/api/client-go
			// Replace gitlab.String() with gitlab.Ptr() in new client
			//nolint:staticcheck // SA1019: gitlab.String is deprecated, use Ptr instead
			Sort: gitlab.String("asc"),
		},
		gitlab.WithContext(ctx),
	)
	if err != nil {
		return nil, fmt.Errorf("failed to list comments: %w", err)
	}

	// Find comment with marker.
	for _, note := range notes {
		if strings.Contains(note.Body, CommentMarker) {
			return note, nil
		}
	}

	return nil, nil // Not found, but no error
}

// UpdateComment updates an existing comment on a merge request.
// The comment body should include the CommentMarker.
//
// Returns the updated comment and any error.
func (s *CommentService) UpdateComment(ctx context.Context, noteID int, body string) (*gitlab.Note, error) {
	if noteID <= 0 {
		return nil, fmt.Errorf("invalid note ID: %d", noteID)
	}
	if body == "" {
		return nil, fmt.Errorf("comment body cannot be empty")
	}

	// Get MR IID from the note (we need it for the update call).
	// For now, we'll need to find the note first or pass MR IID separately.
	// GitLab API requires MR IID for updating notes.
	// This is a limitation - we'll need to store MR IID or find it from the note.
	// For simplicity, we'll require MR IID to be passed or stored.
	// Actually, looking at the GitLab API, UpdateMergeRequestNote requires project ID and MR IID.
	// We'll need to modify this to accept MR IID as a parameter.

	return nil, fmt.Errorf("UpdateComment requires MR IID - use UpdateMergeRequestNote directly")
}

// UpdateMergeRequestNote updates a note on a merge request.
// This is the proper way to update a GitLab MR note.
func (s *CommentService) UpdateMergeRequestNote(ctx context.Context, mrIID, noteID int, body string) (*gitlab.Note, error) {
	if mrIID <= 0 {
		return nil, fmt.Errorf("invalid MR IID: %d", mrIID)
	}
	if noteID <= 0 {
		return nil, fmt.Errorf("invalid note ID: %d", noteID)
	}
	if body == "" {
		return nil, fmt.Errorf("comment body cannot be empty")
	}

	// Ensure marker is in the body.
	if !strings.Contains(body, CommentMarker) {
		body = CommentMarker + "\n\n" + body
	}

	note, _, err := s.client.GetClient().Notes.UpdateMergeRequestNote(
		s.client.GetProjectID(),
		mrIID,
		noteID,
		&gitlab.UpdateMergeRequestNoteOptions{
			// TODO: Migrate from github.com/xanzy/go-gitlab to gitlab.com/gitlab-org/api/client-go
			// Replace gitlab.String() with gitlab.Ptr() in new client
			//nolint:staticcheck // SA1019: gitlab.String is deprecated, use Ptr instead
			Body: gitlab.String(body),
		},
		gitlab.WithContext(ctx),
	)
	if err != nil {
		return nil, fmt.Errorf("failed to update comment: %w", err)
	}

	return note, nil
}

// CreateOrUpdateComment creates a new comment or updates an existing one.
// It first tries to find an existing comment. If found, it updates it.
// Otherwise, it creates a new comment.
//
// Returns the comment (created or updated) and any error.
func (s *CommentService) CreateOrUpdateComment(ctx context.Context, mrIID int, body string) (*gitlab.Note, error) {
	// Try to find existing comment.
	existing, err := s.FindExistingComment(ctx, mrIID)
	if err != nil {
		return nil, fmt.Errorf("failed to find existing comment: %w", err)
	}

	if existing != nil && existing.ID != 0 {
		// Update existing comment.
		return s.UpdateMergeRequestNote(ctx, mrIID, existing.ID, body)
	}

	// Create new comment.
	return s.CreateComment(ctx, mrIID, body)
}
