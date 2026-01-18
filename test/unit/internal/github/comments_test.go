//go:build unit
// +build unit

package github_test

import (
	"context"
	"strings"
	"testing"

	"github.com/raafeh/terraquote/internal/github"
)

func TestCommentMarker(t *testing.T) {
	if github.CommentMarker == "" {
		t.Error("github.CommentMarker should not be empty")
	}
	if !strings.Contains(github.CommentMarker, "terraquote") {
		t.Error("github.CommentMarker should contain 'terraquote'")
	}
}

func TestNewCommentService(t *testing.T) {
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

	service := github.NewCommentService(client)
	if service == nil {
		t.Fatal("github.NewCommentService() returned nil")
	}
	// Note: We don't test internal field access (service.client) as that's an
	// implementation detail. The service's functionality is tested in other test functions.
}

func TestCreateCommentValidation(t *testing.T) {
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

	service := github.NewCommentService(client)

	tests := []struct {
		name      string
		prNumber  int
		body      string
		wantErr   bool
		errString string
	}{
		{
			name:      "invalid PR number - zero",
			prNumber:  0,
			body:      "test body",
			wantErr:   true,
			errString: "invalid PR number",
		},
		{
			name:      "invalid PR number - negative",
			prNumber:  -1,
			body:      "test body",
			wantErr:   true,
			errString: "invalid PR number",
		},
		{
			name:      "empty body",
			prNumber:  1,
			body:      "",
			wantErr:   true,
			errString: "comment body cannot be empty",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := service.CreateComment(ctx, tt.prNumber, tt.body)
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

func TestUpdateCommentValidation(t *testing.T) {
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

	service := github.NewCommentService(client)

	tests := []struct {
		name      string
		commentID int64
		body      string
		wantErr   bool
		errString string
	}{
		{
			name:      "invalid comment ID - zero",
			commentID: 0,
			body:      "test body",
			wantErr:   true,
			errString: "invalid comment ID",
		},
		{
			name:      "invalid comment ID - negative",
			commentID: -1,
			body:      "test body",
			wantErr:   true,
			errString: "invalid comment ID",
		},
		{
			name:      "empty body",
			commentID: 1,
			body:      "",
			wantErr:   true,
			errString: "comment body cannot be empty",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := service.UpdateComment(ctx, tt.commentID, tt.body)
			if (err != nil) != tt.wantErr {
				t.Errorf("UpdateComment() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if tt.wantErr && err != nil {
				if !contains(err.Error(), tt.errString) {
					t.Errorf("UpdateComment() error = %v, want error containing %v", err, tt.errString)
				}
			}
		})
	}
}

func TestFindExistingCommentValidation(t *testing.T) {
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

	service := github.NewCommentService(client)

	tests := []struct {
		name      string
		prNumber  int
		wantErr   bool
		errString string
	}{
		{
			name:      "invalid PR number - zero",
			prNumber:  0,
			wantErr:   true,
			errString: "invalid PR number",
		},
		{
			name:      "invalid PR number - negative",
			prNumber:  -1,
			wantErr:   true,
			errString: "invalid PR number",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := service.FindExistingComment(ctx, tt.prNumber)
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
