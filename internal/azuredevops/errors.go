// Package azuredevops provides Azure DevOps API integration for posting PR comments.
package azuredevops

import (
	"errors"
	"fmt"
	"net/http"
)

var (
	// ErrInvalidPlanFile indicates that the plan file is invalid or cannot be read.
	ErrInvalidPlanFile = errors.New("invalid plan file")

	// ErrAuthenticationFailed indicates that Azure DevOps authentication failed.
	ErrAuthenticationFailed = errors.New("Azure DevOps authentication failed")

	// ErrRateLimitExceeded indicates that Azure DevOps API rate limit was exceeded.
	ErrRateLimitExceeded = errors.New("Azure DevOps API rate limit exceeded")

	// ErrAPIError indicates a generic Azure DevOps API error.
	ErrAPIError = errors.New("Azure DevOps API error")
)

// APIError represents an Azure DevOps API error with additional context.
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

// RateLimitInfo contains information about Azure DevOps API rate limits.
type RateLimitInfo struct {
	// Limit is the rate limit (requests per hour).
	Limit int

	// Remaining is the number of requests remaining.
	Remaining int

	// Reset is the time when the rate limit resets (Unix timestamp).
	Reset int64
}

// HandleAPIError processes an Azure DevOps API error and returns an appropriate error.
// It checks for rate limit errors, authentication errors, and other API errors.
func HandleAPIError(err error, resp *http.Response) error {
	if err == nil {
		return nil
	}

	// Check for rate limit error.
	if resp != nil && resp.StatusCode == http.StatusTooManyRequests {
		rateLimitInfo := extractRateLimitInfo(resp)
		return &APIError{
			Message:       "Azure DevOps API rate limit exceeded",
			StatusCode:    resp.StatusCode,
			RateLimitInfo: rateLimitInfo,
			Err:           ErrRateLimitExceeded,
		}
	}

	// Check for authentication error.
	if resp != nil && resp.StatusCode == http.StatusUnauthorized {
		return &APIError{
			Message:    "Azure DevOps authentication failed",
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
		Message:    "Azure DevOps API error",
		StatusCode: statusCode,
		Err:        err,
	}
}

// extractRateLimitInfo extracts rate limit information from an Azure DevOps API response.
func extractRateLimitInfo(resp *http.Response) *RateLimitInfo {
	if resp == nil {
		return nil
	}

	// Azure DevOps rate limit headers.
	limit := 0
	remaining := 0
	reset := int64(0)

	// Try to parse rate limit headers.
	// Azure DevOps uses X-RateLimit-* headers.
	// For now, we'll return nil if headers aren't available.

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
