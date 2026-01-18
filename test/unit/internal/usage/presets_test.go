//go:build unit
// +build unit

package usage_test

import (
	"testing"

	"github.com/raafeh/terraquote/internal/usage"
)

func TestPresetProfiles(t *testing.T) {
	tests := []struct {
		name     string
		profile  *usage.Profile
		checkFn  func(*usage.Profile) bool
		checkMsg string
	}{
		{
			name:    "low profile exists",
			profile: usage.LowProfile(),
			checkFn: func(p *usage.Profile) bool {
				return p != nil && p.ResourceTypes != nil
			},
			checkMsg: "low profile should exist and have resource types",
		},
		{
			name:    "medium profile exists",
			profile: usage.MediumProfile(),
			checkFn: func(p *usage.Profile) bool {
				return p != nil && p.ResourceTypes != nil
			},
			checkMsg: "medium profile should exist and have resource types",
		},
		{
			name:    "high profile exists",
			profile: usage.HighProfile(),
			checkFn: func(p *usage.Profile) bool {
				return p != nil && p.ResourceTypes != nil
			},
			checkMsg: "high profile should exist and have resource types",
		},
		{
			name:    "low profile has S3 values",
			profile: usage.LowProfile(),
			checkFn: func(p *usage.Profile) bool {
				storage := p.GetUsageValue("aws_s3_bucket", "storage_gb")
				return storage == 10
			},
			checkMsg: "low profile S3 storage should be 10 GB",
		},
		{
			name:    "medium profile has S3 values",
			profile: usage.MediumProfile(),
			checkFn: func(p *usage.Profile) bool {
				storage := p.GetUsageValue("aws_s3_bucket", "storage_gb")
				return storage == 100
			},
			checkMsg: "medium profile S3 storage should be 100 GB",
		},
		{
			name:    "high profile has S3 values",
			profile: usage.HighProfile(),
			checkFn: func(p *usage.Profile) bool {
				storage := p.GetUsageValue("aws_s3_bucket", "storage_gb")
				return storage == 1000
			},
			checkMsg: "high profile S3 storage should be 1000 GB",
		},
		{
			name:    "low profile has Lambda values",
			profile: usage.LowProfile(),
			checkFn: func(p *usage.Profile) bool {
				invocations := p.GetUsageValue("aws_lambda_function", "invocations")
				return invocations == 100000
			},
			checkMsg: "low profile Lambda invocations should be 100K",
		},
		{
			name:    "medium profile has Lambda values",
			profile: usage.MediumProfile(),
			checkFn: func(p *usage.Profile) bool {
				invocations := p.GetUsageValue("aws_lambda_function", "invocations")
				return invocations == 1000000
			},
			checkMsg: "medium profile Lambda invocations should be 1M",
		},
		{
			name:    "high profile has Lambda values",
			profile: usage.HighProfile(),
			checkFn: func(p *usage.Profile) bool {
				invocations := p.GetUsageValue("aws_lambda_function", "invocations")
				return invocations == 10000000
			},
			checkMsg: "high profile Lambda invocations should be 10M",
		},
		{
			name:    "profiles increase from low to high",
			profile: nil,
			checkFn: func(p *usage.Profile) bool {
				low := usage.LowProfile()
				medium := usage.MediumProfile()
				high := usage.HighProfile()

				lowStorage := low.GetUsageValue("aws_s3_bucket", "storage_gb")
				mediumStorage := medium.GetUsageValue("aws_s3_bucket", "storage_gb")
				highStorage := high.GetUsageValue("aws_s3_bucket", "storage_gb")

				return lowStorage < mediumStorage && mediumStorage < highStorage
			},
			checkMsg: "profiles should increase from low to high",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if !tt.checkFn(tt.profile) {
				t.Errorf("%s", tt.checkMsg)
			}
		})
	}
}

func TestGetPresetProfile(t *testing.T) {
	tests := []struct {
		name string
		key  string
		want *usage.Profile
	}{
		{
			name: "get low profile",
			key:  "low",
			want: usage.LowProfile(),
		},
		{
			name: "get medium profile",
			key:  "medium",
			want: usage.MediumProfile(),
		},
		{
			name: "get high profile",
			key:  "high",
			want: usage.HighProfile(),
		},
		{
			name: "non-existent profile",
			key:  "nonexistent",
			want: nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := usage.GetPresetProfile(tt.key)
			if tt.want == nil {
				if got != nil {
					t.Errorf("usage.GetPresetProfile() = %v, want nil", got)
				}
			} else {
				// Compare key values instead of pointer equality
				if got == nil {
					t.Errorf("usage.GetPresetProfile() = nil, want non-nil")
					return
				}
				// Check that S3 storage values match as a proxy for equality
				gotStorage := got.GetUsageValue("aws_s3_bucket", "storage_gb")
				wantStorage := tt.want.GetUsageValue("aws_s3_bucket", "storage_gb")
				if gotStorage != wantStorage {
					t.Errorf("usage.GetPresetProfile() storage = %v, want %v", gotStorage, wantStorage)
				}
			}
		})
	}
}

func TestHasPresetProfile(t *testing.T) {
	tests := []struct {
		name string
		key  string
		want bool
	}{
		{
			name: "has low profile",
			key:  "low",
			want: true,
		},
		{
			name: "has medium profile",
			key:  "medium",
			want: true,
		},
		{
			name: "has high profile",
			key:  "high",
			want: true,
		},
		{
			name: "does not have nonexistent profile",
			key:  "nonexistent",
			want: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := usage.HasPresetProfile(tt.key)
			if got != tt.want {
				t.Errorf("usage.HasPresetProfile() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestListPresetProfiles(t *testing.T) {
	got := usage.ListPresetProfiles()
	if len(got) != 3 {
		t.Errorf("usage.ListPresetProfiles() length = %v, want 3", len(got))
	}

	expected := map[string]bool{
		"low":    true,
		"medium": true,
		"high":   true,
	}

	for _, name := range got {
		if !expected[name] {
			t.Errorf("usage.ListPresetProfiles() contains unexpected profile: %s", name)
		}
	}
}
