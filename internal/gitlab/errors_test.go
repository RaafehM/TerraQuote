package gitlab

import (
	"errors"
	"net/http"
	"testing"
)

func TestAPIError(t *testing.T) {
	err := &APIError{
		Message:    "test error",
		StatusCode: 500,
		Err:        errors.New("underlying error"),
	}

	if err.Error() == "" {
		t.Error("APIError.Error() should not return empty string")
	}

	if !errors.Is(err, err.Err) {
		t.Error("APIError should unwrap to underlying error")
	}

	unwrapped := errors.Unwrap(err)
	if unwrapped == nil {
		t.Error("APIError.Unwrap() should return underlying error")
	}
}

func TestHandleAPIError(t *testing.T) {
	tests := []struct {
		name        string
		err         error
		resp        *http.Response
		wantErr     bool
		errType     error
		checkFunc   func(error) bool
	}{
		{
			name:    "nil error",
			err:     nil,
			resp:    nil,
			wantErr: false,
		},
		{
			name:    "rate limit error",
			err:     errors.New("rate limit"),
			resp:    &http.Response{StatusCode: http.StatusTooManyRequests},
			wantErr: true,
			checkFunc: func(err error) bool {
				return IsRateLimitError(err)
			},
		},
		{
			name:    "authentication error",
			err:     errors.New("unauthorized"),
			resp:    &http.Response{StatusCode: http.StatusUnauthorized},
			wantErr: true,
			checkFunc: func(err error) bool {
				return IsAuthenticationError(err)
			},
		},
		{
			name:    "generic API error",
			err:     errors.New("server error"),
			resp:    &http.Response{StatusCode: http.StatusInternalServerError},
			wantErr: true,
			checkFunc: func(err error) bool {
				var apiErr *APIError
				return errors.As(err, &apiErr) && apiErr.StatusCode == http.StatusInternalServerError
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := HandleAPIError(tt.err, tt.resp)
			if (result != nil) != tt.wantErr {
				t.Errorf("HandleAPIError() error = %v, wantErr %v", result, tt.wantErr)
				return
			}
			if tt.wantErr && tt.checkFunc != nil {
				if !tt.checkFunc(result) {
					t.Errorf("HandleAPIError() did not produce expected error type")
				}
			}
		})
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
			if got := IsRateLimitError(tt.err); got != tt.want {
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
			if got := IsAuthenticationError(tt.err); got != tt.want {
				t.Errorf("IsAuthenticationError() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestGetRateLimitInfo(t *testing.T) {
	rateLimitInfo := &RateLimitInfo{
		Limit:     1000,
		Remaining: 500,
		Reset:     1234567890,
	}

	err := &APIError{
		RateLimitInfo: rateLimitInfo,
	}

	info := GetRateLimitInfo(err)
	if info == nil {
		t.Error("GetRateLimitInfo() should return rate limit info")
	}
	if info != nil && info.Limit != 1000 {
		t.Errorf("GetRateLimitInfo() Limit = %v, want 1000", info.Limit)
	}

	genericErr := errors.New("generic error")
	info = GetRateLimitInfo(genericErr)
	if info != nil {
		t.Error("GetRateLimitInfo() should return nil for non-APIError")
	}
}
