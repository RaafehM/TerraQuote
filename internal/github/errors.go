// Package github provides GitHub API integration for posting PR comments.
package github

import (
	"errors"
	"fmt"
	"net/http"

	"github.com/google/go-github/v60/github"
)

var (
	// ErrInvalidPlanFile indicates that the plan file is invalid or cannot be read.
	ErrInvalidPlanFile = errors.New("invalid plan file")

	// ErrAuthenticationFailed indicates that GitHub authentication failed.
	ErrAuthenticationFailed = errors.New("GitHub authentication failed")

	// ErrRateLimitExceeded indicates that GitHub API rate limit was exceeded.
	ErrRateLimitExceeded = errors.New("GitHub API rate limit exceeded")

	// ErrAPIError indicates a generic GitHub API error.
	ErrAPIError = errors.New("GitHub API error")
)

// APIError represents a GitHub API error with additional context.
type APIError struct {
	// Message is the error message.
	Message string

	// StatusCode is the HTTP status code (if available).
	StatusCode int

	// RateLimitInfo contains rate limit information (if available).
	RateLimitInfo *RateLimitInfo

	// Underlying error.
	Err error
}

// Error implements the error interface.
func (e *APIError) Error() string {
	if e.Message != "" {
		return fmt.Sprintf("%s: %v", e.Message, e.Err)
	}
	return e.Err.Error()
}

// Unwrap returns the underlying error.
func (e *APIError) Unwrap() error {
	return e.Err
}

// RateLimitInfo contains information about GitHub API rate limits.
type RateLimitInfo struct {
	// Limit is the rate limit (requests per hour).
	Limit int

	// Remaining is the number of requests remaining.
	Remaining int

	// Reset is the time when the rate limit resets (Unix timestamp).
	Reset int64
}

// HandleAPIError processes a GitHub API error and returns an appropriate error.
// It checks for rate limit errors, authentication errors, and other API errors.
func HandleAPIError(err error, resp *github.Response) error {
	if err == nil {
		return nil
	}

	// Check for rate limit error.
	if resp != nil && resp.StatusCode == http.StatusForbidden {
		rateLimitInfo := extractRateLimitInfo(resp)
		if rateLimitInfo != nil && rateLimitInfo.Remaining == 0 {
			return &APIError{
				Message:       "GitHub API rate limit exceeded",
				StatusCode:    resp.StatusCode,
				RateLimitInfo: rateLimitInfo,
				Err:           ErrRateLimitExceeded,
			}
		}
	}

	// Check for authentication error.
	if resp != nil && resp.StatusCode == http.StatusUnauthorized {
		return &APIError{
			Message:    "GitHub authentication failed",
			StatusCode: resp.StatusCode,
			Err:        ErrAuthenticationFailed,
		}
	}

	// Generic API error.
	statusCode := 0
	if resp != nil {
		statusCode = resp.StatusCode
	}

	return &APIError{
		Message:    "GitHub API error",
		StatusCode: statusCode,
		Err:        err,
	}
}

// extractRateLimitInfo extracts rate limit information from a GitHub API response.
func extractRateLimitInfo(resp *github.Response) *RateLimitInfo {
	if resp == nil {
		return nil
	}

	limit := resp.Rate.Limit
	remaining := resp.Rate.Remaining
	reset := resp.Rate.Reset.Unix()

	return &RateLimitInfo{
		Limit:     limit,
		Remaining: remaining,
		Reset:     reset,
	}
}

// IsRateLimitError checks if an error is a rate limit error.
func IsRateLimitError(err error) bool {
	var apiErr *APIError
	if errors.As(err, &apiErr) {
		return apiErr.Err == ErrRateLimitExceeded
	}
	return false
}

// IsAuthenticationError checks if an error is an authentication error.
func IsAuthenticationError(err error) bool {
	var apiErr *APIError
	if errors.As(err, &apiErr) {
		return apiErr.Err == ErrAuthenticationFailed
	}
	return false
}

// GetRateLimitInfo extracts rate limit information from an error (if available).
func GetRateLimitInfo(err error) *RateLimitInfo {
	var apiErr *APIError
	if errors.As(err, &apiErr) {
		return apiErr.RateLimitInfo
	}
	return nil
}
