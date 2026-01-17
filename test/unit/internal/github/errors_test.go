//go:build unit
// +build unit

package github_test

import (
	stderrors "errors"
	"net/http"
	"testing"
	"time"

	gh "github.com/google/go-github/v60/github"
	"github.com/raafeh/terraquote/internal/github"
)

func TestHandleAPIError_NilError(t *testing.T) {
	err := github.HandleAPIError(nil, nil)
	if err != nil {
		t.Errorf("github.HandleAPIError(nil, nil) = %v, want nil", err)
	}
}

func TestHandleAPIError_RateLimit(t *testing.T) {
	rateLimitInfo := &github.RateLimitInfo{
		Limit:     5000,
		Remaining: 0,
		Reset:     1234567890,
	}

	resp := &gh.Response{
		Response: &http.Response{
			StatusCode: http.StatusForbidden,
		},
		Rate: gh.Rate{
			Limit:     5000,
			Remaining: 0,
			Reset:     gh.Timestamp{Time: time.Unix(1234567890, 0)},
		},
	}

	err := stderrors.New("rate limit exceeded")
	apiErr := github.HandleAPIError(err, resp)

	if apiErr == nil {
		t.Fatal("github.HandleAPIError() returned nil, want error")
	}

	var githubErr *github.APIError
	if !stderrors.As(apiErr, &githubErr) {
		t.Fatalf("github.HandleAPIError() error type = %T, want *github.APIError", apiErr)
	}

	if githubErr.Err != github.ErrRateLimitExceeded {
		t.Errorf("github.HandleAPIError() Err = %v, want github.ErrRateLimitExceeded", githubErr.Err)
	}

	if githubErr.RateLimitInfo == nil {
		t.Fatal("github.HandleAPIError() github.RateLimitInfo is nil")
	}

	if githubErr.RateLimitInfo.Limit != rateLimitInfo.Limit {
		t.Errorf("github.HandleAPIError() github.RateLimitInfo.Limit = %v, want %v", githubErr.RateLimitInfo.Limit, rateLimitInfo.Limit)
	}
}

func TestHandleAPIError_Authentication(t *testing.T) {
	resp := &gh.Response{
		Response: &http.Response{
			StatusCode: http.StatusUnauthorized,
		},
	}

	err := stderrors.New("authentication failed")
	apiErr := github.HandleAPIError(err, resp)

	if apiErr == nil {
		t.Fatal("github.HandleAPIError() returned nil, want error")
	}

	var githubErr *github.APIError
	if !stderrors.As(apiErr, &githubErr) {
		t.Fatalf("github.HandleAPIError() error type = %T, want *github.APIError", apiErr)
	}

	if githubErr.Err != github.ErrAuthenticationFailed {
		t.Errorf("github.HandleAPIError() Err = %v, want github.ErrAuthenticationFailed", githubErr.Err)
	}
}

func TestHandleAPIError_Generic(t *testing.T) {
	resp := &gh.Response{
		Response: &http.Response{
			StatusCode: http.StatusInternalServerError,
		},
	}

	err := stderrors.New("internal server error")
	apiErr := github.HandleAPIError(err, resp)

	if apiErr == nil {
		t.Fatal("github.HandleAPIError() returned nil, want error")
	}

	var githubErr *github.APIError
	if !stderrors.As(apiErr, &githubErr) {
		t.Fatalf("github.HandleAPIError() error type = %T, want *github.APIError", apiErr)
	}

	if githubErr.StatusCode != http.StatusInternalServerError {
		t.Errorf("github.HandleAPIError() StatusCode = %v, want %v", githubErr.StatusCode, http.StatusInternalServerError)
	}
}

func TestIsRateLimitError(t *testing.T) {
	tests := []struct {
		name string
		err  error
		want bool
	}{
		{
			name: "rate limit error",
			err: &github.APIError{
				Err: github.ErrRateLimitExceeded,
			},
			want: true,
		},
		{
			name: "authentication error",
			err: &github.APIError{
				Err: github.ErrAuthenticationFailed,
			},
			want: false,
		},
		{
			name: "generic error",
			err:  stderrors.New("generic error"),
			want: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := github.IsRateLimitError(tt.err)
			if got != tt.want {
				t.Errorf("github.IsRateLimitError() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestIsAuthenticationError(t *testing.T) {
	tests := []struct {
		name string
		err  error
		want bool
	}{
		{
			name: "authentication error",
			err: &github.APIError{
				Err: github.ErrAuthenticationFailed,
			},
			want: true,
		},
		{
			name: "rate limit error",
			err: &github.APIError{
				Err: github.ErrRateLimitExceeded,
			},
			want: false,
		},
		{
			name: "generic error",
			err:  stderrors.New("generic error"),
			want: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := github.IsAuthenticationError(tt.err)
			if got != tt.want {
				t.Errorf("github.IsAuthenticationError() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestGetRateLimitInfo(t *testing.T) {
	rateLimitInfo := &github.RateLimitInfo{
		Limit:     5000,
		Remaining: 100,
		Reset:     1234567890,
	}

	err := &github.APIError{
		RateLimitInfo: rateLimitInfo,
		Err:           github.ErrRateLimitExceeded,
	}

	got := github.GetRateLimitInfo(err)
	if got == nil {
		t.Fatal("github.GetRateLimitInfo() returned nil")
	}

	if got.Limit != rateLimitInfo.Limit {
		t.Errorf("github.GetRateLimitInfo() Limit = %v, want %v", got.Limit, rateLimitInfo.Limit)
	}
}

func TestGetRateLimitInfo_NoInfo(t *testing.T) {
	err := stderrors.New("generic error")
	got := github.GetRateLimitInfo(err)
	if got != nil {
		t.Errorf("github.GetRateLimitInfo() = %v, want nil", got)
	}
}
