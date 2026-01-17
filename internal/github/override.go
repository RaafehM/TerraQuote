package github

import (
	"context"
	"fmt"
	"strings"

	"github.com/google/go-github/v60/github"
)

// OverrideStatus represents the status of a cost threshold override.
type OverrideStatus struct {
	// Approved indicates whether the threshold override is approved.
	Approved bool
	// Method is the method of approval: "label", "comment", or "" if not approved.
	Method string
	// Approver is the username of the person who approved (if available).
	Approver string
	// Reason is any reason provided in the approval (if available).
	Reason string
}

// OverrideService provides methods for checking cost threshold overrides.
type OverrideService struct {
	client *Client
}

// NewOverrideService creates a new override service.
func NewOverrideService(client *Client) *OverrideService {
	return &OverrideService{
		client: client,
	}
}

// CheckOverride checks if a cost threshold override is approved for a pull request.
// It checks for:
// 1. PR labels: "cost-approval" or "cost-override"
// 2. PR comments containing "/cost-approve" or "/approve-cost"
//
// Returns the override status and any error.
func (s *OverrideService) CheckOverride(ctx context.Context, prNumber int) (*OverrideStatus, error) {
	if prNumber <= 0 {
		return nil, fmt.Errorf("invalid PR number: %d", prNumber)
	}

	status := &OverrideStatus{
		Approved: false,
	}

	// Check for approval labels.
	labels, err := s.checkLabels(ctx, prNumber)
	if err != nil {
		return nil, fmt.Errorf("failed to check labels: %w", err)
	}
	if labels.Approved {
		return labels, nil
	}

	// Check for approval comments.
	comments, err := s.checkComments(ctx, prNumber)
	if err != nil {
		return nil, fmt.Errorf("failed to check comments: %w", err)
	}
	if comments.Approved {
		return comments, nil
	}

	return status, nil
}

// checkLabels checks if the PR has approval labels.
func (s *OverrideService) checkLabels(ctx context.Context, prNumber int) (*OverrideStatus, error) {
	// Get PR to check labels.
	pr, _, err := s.client.GetClient().PullRequests.Get(
		ctx,
		s.client.GetOwner(),
		s.client.GetRepo(),
		prNumber,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to get PR: %w", err)
	}

	// Check for approval labels.
	approvalLabels := []string{"cost-approval", "cost-override"}
	for _, label := range pr.Labels {
		if label.Name != nil {
			for _, approvalLabel := range approvalLabels {
				if *label.Name == approvalLabel {
					return &OverrideStatus{
						Approved: true,
						Method:   "label",
					}, nil
				}
			}
		}
	}

	return &OverrideStatus{Approved: false}, nil
}

// checkComments checks if the PR has approval comments.
func (s *OverrideService) checkComments(ctx context.Context, prNumber int) (*OverrideStatus, error) {
	// List all comments on the PR.
	comments, _, err := s.client.GetClient().Issues.ListComments(
		ctx,
		s.client.GetOwner(),
		s.client.GetRepo(),
		prNumber,
		&github.IssueListCommentsOptions{
			Sort:      github.String("created"),
			Direction: github.String("desc"), // Most recent first.
		},
	)
	if err != nil {
		return nil, fmt.Errorf("failed to list comments: %w", err)
	}

	// Check for approval commands in comments.
	approvalCommands := []string{"/cost-approve", "/approve-cost", "/cost-approval"}
	for _, comment := range comments {
		if comment.Body == nil {
			continue
		}

		body := strings.ToLower(strings.TrimSpace(*comment.Body))
		for _, cmd := range approvalCommands {
			if strings.Contains(body, strings.ToLower(cmd)) {
				approver := ""
				if comment.User != nil && comment.User.Login != nil {
					approver = *comment.User.Login
				}

				// Try to extract reason from comment (text after command).
				reason := s.ExtractReason(*comment.Body, cmd)

				return &OverrideStatus{
					Approved: true,
					Method:   "comment",
					Approver: approver,
					Reason:   reason,
				}, nil
			}
		}
	}

	return &OverrideStatus{Approved: false}, nil
}

// ExtractReason extracts a reason from a comment after an approval command.
// Looks for text on the same line or next line after the command.
// This function is exported for testing purposes.
func (s *OverrideService) ExtractReason(commentBody, command string) string {
	lines := strings.Split(commentBody, "\n")
	commandLower := strings.ToLower(command)

	for i, line := range lines {
		if strings.Contains(strings.ToLower(line), commandLower) {
			// Check same line for reason.
			parts := strings.SplitN(line, command, 2)
			if len(parts) > 1 {
				reason := strings.TrimSpace(parts[1])
				if reason != "" {
					return reason
				}
			}

			// Check next line for reason.
			if i+1 < len(lines) {
				nextLine := strings.TrimSpace(lines[i+1])
				if nextLine != "" && !strings.HasPrefix(nextLine, "/") {
					return nextLine
				}
			}
		}
	}

	return ""
}
