package github

import (
	"errors"
	"net/http"
	"testing"
	"time"

	"github.com/google/go-github/v60/github"
)

func TestHandleAPIError_NilError(t *testing.T) {
	err := HandleAPIError(nil, nil)
	if err != nil {
		t.Errorf("HandleAPIError(nil, nil) = %v, want nil", err)
	}
}

func TestHandleAPIError_RateLimit(t *testing.T) {
	rateLimitInfo := &RateLimitInfo{
		Limit:     5000,
		Remaining: 0,
		Reset:     1234567890,
	}

	resp := &github.Response{
		Response: &http.Response{
			StatusCode: http.StatusForbidden,
		},
		Rate: github.Rate{
			Limit:     5000,
			Remaining: 0,
			Reset:     github.Timestamp{Time: time.Unix(1234567890, 0)},
		},
	}

	err := errors.New("rate limit exceeded")
	apiErr := HandleAPIError(err, resp)

	if apiErr == nil {
		t.Fatal("HandleAPIError() returned nil, want error")
	}

	var githubErr *APIError
	if !errors.As(apiErr, &githubErr) {
		t.Fatalf("HandleAPIError() error type = %T, want *APIError", apiErr)
	}

	if githubErr.Err != ErrRateLimitExceeded {
		t.Errorf("HandleAPIError() Err = %v, want ErrRateLimitExceeded", githubErr.Err)
	}

	if githubErr.RateLimitInfo == nil {
		t.Fatal("HandleAPIError() RateLimitInfo is nil")
	}

	if githubErr.RateLimitInfo.Limit != rateLimitInfo.Limit {
		t.Errorf("HandleAPIError() RateLimitInfo.Limit = %v, want %v", githubErr.RateLimitInfo.Limit, rateLimitInfo.Limit)
	}
}

func TestHandleAPIError_Authentication(t *testing.T) {
	resp := &github.Response{
		Response: &http.Response{
			StatusCode: http.StatusUnauthorized,
		},
	}

	err := errors.New("authentication failed")
	apiErr := HandleAPIError(err, resp)

	if apiErr == nil {
		t.Fatal("HandleAPIError() returned nil, want error")
	}

	var githubErr *APIError
	if !errors.As(apiErr, &githubErr) {
		t.Fatalf("HandleAPIError() error type = %T, want *APIError", apiErr)
	}

	if githubErr.Err != ErrAuthenticationFailed {
		t.Errorf("HandleAPIError() Err = %v, want ErrAuthenticationFailed", githubErr.Err)
	}
}

func TestHandleAPIError_Generic(t *testing.T) {
	resp := &github.Response{
		Response: &http.Response{
			StatusCode: http.StatusInternalServerError,
		},
	}

	err := errors.New("internal server error")
	apiErr := HandleAPIError(err, resp)

	if apiErr == nil {
		t.Fatal("HandleAPIError() returned nil, want error")
	}

	var githubErr *APIError
	if !errors.As(apiErr, &githubErr) {
		t.Fatalf("HandleAPIError() error type = %T, want *APIError", apiErr)
	}

	if githubErr.StatusCode != http.StatusInternalServerError {
		t.Errorf("HandleAPIError() StatusCode = %v, want %v", githubErr.StatusCode, http.StatusInternalServerError)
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
			err: &APIError{
				Err: ErrRateLimitExceeded,
			},
			want: true,
		},
		{
			name: "authentication error",
			err: &APIError{
				Err: ErrAuthenticationFailed,
			},
			want: false,
		},
		{
			name: "generic error",
			err:  errors.New("generic error"),
			want: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := IsRateLimitError(tt.err)
			if got != tt.want {
				t.Errorf("IsRateLimitError() = %v, want %v", got, tt.want)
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
			err: &APIError{
				Err: ErrAuthenticationFailed,
			},
			want: true,
		},
		{
			name: "rate limit error",
			err: &APIError{
				Err: ErrRateLimitExceeded,
			},
			want: false,
		},
		{
			name: "generic error",
			err:  errors.New("generic error"),
			want: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := IsAuthenticationError(tt.err)
			if got != tt.want {
				t.Errorf("IsAuthenticationError() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestGetRateLimitInfo(t *testing.T) {
	rateLimitInfo := &RateLimitInfo{
		Limit:     5000,
		Remaining: 100,
		Reset:     1234567890,
	}

	err := &APIError{
		RateLimitInfo: rateLimitInfo,
		Err:           ErrRateLimitExceeded,
	}

	got := GetRateLimitInfo(err)
	if got == nil {
		t.Fatal("GetRateLimitInfo() returned nil")
	}

	if got.Limit != rateLimitInfo.Limit {
		t.Errorf("GetRateLimitInfo() Limit = %v, want %v", got.Limit, rateLimitInfo.Limit)
	}
}

func TestGetRateLimitInfo_NoInfo(t *testing.T) {
	err := errors.New("generic error")
	got := GetRateLimitInfo(err)
	if got != nil {
		t.Errorf("GetRateLimitInfo() = %v, want nil", got)
	}
}
