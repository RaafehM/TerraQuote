//go:build unit
// +build unit

package usage_test

import (
	"testing"

	"github.com/raafeh/terraquote/internal/usage"
)

func TestParser_ParseYAML(t *testing.T) {
	tests := []struct {
		name    string
		data    string
		want    *usage.UsageProfile
		wantErr bool
	}{
		{
			name: "valid YAML with single profile",
			data: `
profiles:
  production:
    aws_s3_bucket:
      storage_gb: 500
      put_requests: 50000
      get_requests: 1000000
    aws_lambda_function:
      invocations: 10000000
      duration_gb_seconds: 1000
`,
			want: &usage.UsageProfile{
				Profiles: map[string]*usage.Profile{
					"production": {
						ResourceTypes: map[string]map[string]float64{
							"aws_s3_bucket": {
								"storage_gb":   500,
								"put_requests": 50000,
								"get_requests": 1000000,
							},
							"aws_lambda_function": {
								"invocations":         10000000,
								"duration_gb_seconds": 1000,
							},
						},
					},
				},
			},
			wantErr: false,
		},
		{
			name: "valid YAML with multiple profiles",
			data: `
profiles:
  low:
    aws_s3_bucket:
      storage_gb: 10
  medium:
    aws_s3_bucket:
      storage_gb: 100
  high:
    aws_s3_bucket:
      storage_gb: 1000
`,
			want: &usage.UsageProfile{
				Profiles: map[string]*usage.Profile{
					"low": {
						ResourceTypes: map[string]map[string]float64{
							"aws_s3_bucket": {
								"storage_gb": 10,
							},
						},
					},
					"medium": {
						ResourceTypes: map[string]map[string]float64{
							"aws_s3_bucket": {
								"storage_gb": 100,
							},
						},
					},
					"high": {
						ResourceTypes: map[string]map[string]float64{
							"aws_s3_bucket": {
								"storage_gb": 1000,
							},
						},
					},
				},
			},
			wantErr: false,
		},
		{
			name: "missing profiles key",
			data: `
something_else:
  value: 123
`,
			want:    nil,
			wantErr: true,
		},
		{
			name: "invalid profile structure",
			data: `
profiles:
  production: "not a map"
`,
			want:    nil,
			wantErr: true,
		},
		{
			name: "negative usage value",
			data: `
profiles:
  production:
    aws_s3_bucket:
      storage_gb: -10
`,
			want:    nil,
			wantErr: true,
		},
		{
			name: "invalid usage value type",
			data: `
profiles:
  production:
    aws_s3_bucket:
      storage_gb: "not a number"
`,
			want:    nil,
			wantErr: true,
		},
	}

	parser := usage.NewParser()
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := parser.ParseYAML([]byte(tt.data))
			if (err != nil) != tt.wantErr {
				t.Errorf("ParseYAML() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !tt.wantErr {
				if !profilesEqual(got, tt.want) {
					t.Errorf("ParseYAML() = %+v, want %+v", got, tt.want)
				}
			}
		})
	}
}

func TestParser_ParseJSON(t *testing.T) {
	tests := []struct {
		name    string
		data    string
		want    *usage.UsageProfile
		wantErr bool
	}{
		{
			name: "valid JSON with single profile",
			data: `{
  "profiles": {
    "production": {
      "aws_s3_bucket": {
        "storage_gb": 500,
        "put_requests": 50000,
        "get_requests": 1000000
      },
      "aws_lambda_function": {
        "invocations": 10000000,
        "duration_gb_seconds": 1000
      }
    }
  }
}`,
			want: &usage.UsageProfile{
				Profiles: map[string]*usage.Profile{
					"production": {
						ResourceTypes: map[string]map[string]float64{
							"aws_s3_bucket": {
								"storage_gb":   500,
								"put_requests": 50000,
								"get_requests": 1000000,
							},
							"aws_lambda_function": {
								"invocations":         10000000,
								"duration_gb_seconds": 1000,
							},
						},
					},
				},
			},
			wantErr: false,
		},
		{
			name: "missing profiles key",
			data: `{
  "something_else": {
    "value": 123
  }
}`,
			want:    nil,
			wantErr: true,
		},
		{
			name: "invalid JSON",
			data: `{
  "profiles": {
    "production": "not a map"
  }
}`,
			want:    nil,
			wantErr: true,
		},
	}

	parser := usage.NewParser()
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := parser.ParseJSON([]byte(tt.data))
			if (err != nil) != tt.wantErr {
				t.Errorf("ParseJSON() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !tt.wantErr {
				if !profilesEqual(got, tt.want) {
					t.Errorf("ParseJSON() = %+v, want %+v", got, tt.want)
				}
			}
		})
	}
}

func TestProfile_GetUsageValue(t *testing.T) {
	profile := &usage.Profile{
		ResourceTypes: map[string]map[string]float64{
			"aws_s3_bucket": {
				"storage_gb":   100,
				"put_requests": 10000,
			},
		},
	}

	tests := []struct {
		name         string
		resourceType string
		usageKey     string
		want         float64
	}{
		{
			name:         "existing value",
			resourceType: "aws_s3_bucket",
			usageKey:     "storage_gb",
			want:         100,
		},
		{
			name:         "non-existent resource type",
			resourceType: "aws_lambda_function",
			usageKey:     "invocations",
			want:         0,
		},
		{
			name:         "non-existent usage key",
			resourceType: "aws_s3_bucket",
			usageKey:     "get_requests",
			want:         0,
		},
		{
			name:         "nil profile",
			resourceType: "aws_s3_bucket",
			usageKey:     "storage_gb",
			want:         0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var p *usage.Profile
			if tt.name != "nil profile" {
				p = profile
			}
			got := p.GetUsageValue(tt.resourceType, tt.usageKey)
			if got != tt.want {
				t.Errorf("GetUsageValue() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestUsageProfile_GetProfile(t *testing.T) {
	up := &usage.UsageProfile{
		Profiles: map[string]*usage.Profile{
			"production": {
				ResourceTypes: map[string]map[string]float64{
					"aws_s3_bucket": {"storage_gb": 500},
				},
			},
		},
	}

	tests := []struct {
		name string
		up   *usage.UsageProfile
		key  string
		want *usage.Profile
	}{
		{
			name: "existing profile",
			up:   up,
			key:  "production",
			want: up.Profiles["production"],
		},
		{
			name: "non-existent profile",
			up:   up,
			key:  "staging",
			want: nil,
		},
		{
			name: "nil usage profile",
			up:   nil,
			key:  "production",
			want: nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.up.GetProfile(tt.key)
			if got != tt.want {
				t.Errorf("GetProfile() = %v, want %v", got, tt.want)
			}
		})
	}
}

// profilesEqual compares two UsageProfile structs for equality.
func profilesEqual(a, b *usage.UsageProfile) bool {
	if a == nil && b == nil {
		return true
	}
	if a == nil || b == nil {
		return false
	}

	if len(a.Profiles) != len(b.Profiles) {
		return false
	}

	for name, profileA := range a.Profiles {
		profileB, ok := b.Profiles[name]
		if !ok {
			return false
		}

		if !profileEqual(profileA, profileB) {
			return false
		}
	}

	return true
}

// profileEqual compares two Profile structs for equality.
func profileEqual(a, b *usage.Profile) bool {
	if a == nil && b == nil {
		return true
	}
	if a == nil || b == nil {
		return false
	}

	if len(a.ResourceTypes) != len(b.ResourceTypes) {
		return false
	}

	for resourceType, usageA := range a.ResourceTypes {
		usageB, ok := b.ResourceTypes[resourceType]
		if !ok {
			return false
		}

		if len(usageA) != len(usageB) {
			return false
		}

		for key, valueA := range usageA {
			valueB, ok := usageB[key]
			if !ok || valueA != valueB {
				return false
			}
		}
	}

	return true
}
