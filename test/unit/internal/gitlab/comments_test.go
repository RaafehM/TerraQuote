//go:build unit
// +build unit

package gitlab_test

import (
	"context"
	"strings"
	"testing"

	"github.com/raafeh/terraquote/internal/gitlab"
)

func TestCommentMarker(t *testing.T) {
	if gitlab.CommentMarker == "" {
		t.Error("gitlab.CommentMarker should not be empty")
	}
	if !strings.Contains(gitlab.CommentMarker, "terraquote") {
		t.Error("gitlab.CommentMarker should contain 'terraquote'")
	}
}

func TestNewCommentService(t *testing.T) {
	ctx := context.Background()
	cfg := gitlab.Config{
		Token:     "test-token",
		ProjectID: "123",
	}

	client, err := gitlab.NewClient(ctx, cfg)
	if err != nil {
		t.Fatalf("gitlab.NewClient() error = %v", err)
	}

	service := gitlab.NewCommentService(client)
	if service == nil {
		t.Fatal("gitlab.NewCommentService() returned nil")
	}
	// Note: We don't test internal field access (service.client) as that's an
	// implementation detail. The service's functionality is tested in other test functions.
}

func TestCreateCommentValidation(t *testing.T) {
	ctx := context.Background()
	cfg := gitlab.Config{
		Token:     "test-token",
		ProjectID: "123",
	}

	client, err := gitlab.NewClient(ctx, cfg)
	if err != nil {
		t.Fatalf("gitlab.NewClient() error = %v", err)
	}

	service := gitlab.NewCommentService(client)

	tests := []struct {
		name      string
		mrIID     int
		body      string
		wantErr   bool
		errString string
	}{
		{
			name:      "invalid MR IID - zero",
			mrIID:     0,
			body:      "test body",
			wantErr:   true,
			errString: "invalid MR IID",
		},
		{
			name:      "invalid MR IID - negative",
			mrIID:     -1,
			body:      "test body",
			wantErr:   true,
			errString: "invalid MR IID",
		},
		{
			name:      "empty body",
			mrIID:     1,
			body:      "",
			wantErr:   true,
			errString: "comment body cannot be empty",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := service.CreateComment(ctx, tt.mrIID, tt.body)
			if (err != nil) != tt.wantErr {
				t.Errorf("CreateComment() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if tt.wantErr && err != nil {
				if !contains(err.Error(), tt.errString) {
					t.Errorf("CreateComment() error = %v, want error containing %v", err, tt.errString)
				}
			}
		})
	}
}

func TestUpdateMergeRequestNoteValidation(t *testing.T) {
	ctx := context.Background()
	cfg := gitlab.Config{
		Token:     "test-token",
		ProjectID: "123",
	}

	client, err := gitlab.NewClient(ctx, cfg)
	if err != nil {
		t.Fatalf("gitlab.NewClient() error = %v", err)
	}

	service := gitlab.NewCommentService(client)

	tests := []struct {
		name      string
		mrIID     int
		noteID    int
		body      string
		wantErr   bool
		errString string
	}{
		{
			name:      "invalid MR IID - zero",
			mrIID:     0,
			noteID:    1,
			body:      "test body",
			wantErr:   true,
			errString: "invalid MR IID",
		},
		{
			name:      "invalid note ID - zero",
			mrIID:     1,
			noteID:    0,
			body:      "test body",
			wantErr:   true,
			errString: "invalid note ID",
		},
		{
			name:      "empty body",
			mrIID:     1,
			noteID:    1,
			body:      "",
			wantErr:   true,
			errString: "comment body cannot be empty",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := service.UpdateMergeRequestNote(ctx, tt.mrIID, tt.noteID, tt.body)
			if (err != nil) != tt.wantErr {
				t.Errorf("UpdateMergeRequestNote() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if tt.wantErr && err != nil {
				if !contains(err.Error(), tt.errString) {
					t.Errorf("UpdateMergeRequestNote() error = %v, want error containing %v", err, tt.errString)
				}
			}
		})
	}
}

func TestFindExistingCommentValidation(t *testing.T) {
	ctx := context.Background()
	cfg := gitlab.Config{
		Token:     "test-token",
		ProjectID: "123",
	}

	client, err := gitlab.NewClient(ctx, cfg)
	if err != nil {
		t.Fatalf("gitlab.NewClient() error = %v", err)
	}

	service := gitlab.NewCommentService(client)

	tests := []struct {
		name      string
		mrIID     int
		wantErr   bool
		errString string
	}{
		{
			name:      "invalid MR IID - zero",
			mrIID:     0,
			wantErr:   true,
			errString: "invalid MR IID",
		},
		{
			name:      "invalid MR IID - negative",
			mrIID:     -1,
			wantErr:   true,
			errString: "invalid MR IID",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := service.FindExistingComment(ctx, tt.mrIID)
			if (err != nil) != tt.wantErr {
				t.Errorf("FindExistingComment() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if tt.wantErr && err != nil {
				if !contains(err.Error(), tt.errString) {
					t.Errorf("FindExistingComment() error = %v, want error containing %v", err, tt.errString)
				}
			}
		})
	}
}
