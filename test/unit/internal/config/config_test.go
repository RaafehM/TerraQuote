//go:build unit
// +build unit

package config_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/raafeh/terraquote/internal/config"
)

func TestParser_ParseYAML(t *testing.T) {
	tests := []struct {
		name    string
		yaml    string
		want    *config.Config
		wantErr bool
	}{
		{
			name: "empty config",
			yaml: "{}",
			want: &config.Config{
				Thresholds: config.ThresholdConfig{
					Environments: make(map[string]config.ThresholdRule),
					Paths:        make(map[string]config.ThresholdRule),
				},
			},
			wantErr: false,
		},
		{
			name: "default threshold only",
			yaml: `
thresholds:
  default:
    monthly_increase: 500
    action: fail
`,
			want: &config.Config{
				Thresholds: config.ThresholdConfig{
					Default: config.ThresholdRule{
						MonthlyIncrease: 500,
						Action:          "fail",
					},
					Environments: make(map[string]config.ThresholdRule),
					Paths:        make(map[string]config.ThresholdRule),
				},
			},
			wantErr: false,
		},
		{
			name: "full configuration",
			yaml: `
thresholds:
  default:
    monthly_increase: 500
    percentage_increase: 25
    action: fail
  environments:
    production:
      monthly_increase: 200
      action: fail
    development:
      monthly_increase: 1000
      action: warn
  paths:
    production/:
      monthly_increase: 200
      action: fail
`,
			want: &config.Config{
				Thresholds: config.ThresholdConfig{
					Default: config.ThresholdRule{
						MonthlyIncrease:    500,
						PercentageIncrease: 25,
						Action:             "fail",
					},
					Environments: map[string]config.ThresholdRule{
						"production": {
							MonthlyIncrease: 200,
							Action:          "fail",
						},
						"development": {
							MonthlyIncrease: 1000,
							Action:          "warn",
						},
					},
					Paths: map[string]config.ThresholdRule{
						"production/": {
							MonthlyIncrease: 200,
							Action:          "fail",
						},
					},
				},
			},
			wantErr: false,
		},
		{
			name: "invalid action",
			yaml: `
thresholds:
  default:
    action: invalid
`,
			want:    nil,
			wantErr: true,
		},
		{
			name: "negative monthly increase",
			yaml: `
thresholds:
  default:
    monthly_increase: -100
`,
			want:    nil,
			wantErr: true,
		},
		{
			name: "percentage out of range",
			yaml: `
thresholds:
  default:
    percentage_increase: 150
`,
			want:    nil,
			wantErr: true,
		},
		{
			name: "pricing and output configuration",
			yaml: `
pricing:
  cache_path: /tmp/cache.db
  default_providers: [aws, azure]
  auto_sync: true
  sync_interval: 24h
  custom_pricing_file: /tmp/custom.yaml
output:
  default_format: json
  default_currency: USD
  show_details: true
  output_file: /tmp/output.txt
usage:
  default_profile: medium
  profiles_file: /tmp/usage.yaml
ci:
  github:
    token: ghp_123
`,
			want: &config.Config{
				Thresholds: config.ThresholdConfig{
					Environments: make(map[string]config.ThresholdRule),
					Paths:        make(map[string]config.ThresholdRule),
				},
				Pricing: &config.PricingConfig{
					CachePath:         "/tmp/cache.db",
					DefaultProviders:  []string{"aws", "azure"},
					AutoSync:          true,
					SyncInterval:      "24h",
					CustomPricingFile: "/tmp/custom.yaml",
				},
				Output: &config.OutputConfig{
					DefaultFormat:   "json",
					DefaultCurrency: "USD",
					ShowDetails:     true,
					OutputFile:      "/tmp/output.txt",
				},
				Usage: &config.UsageConfig{
					DefaultProfile: "medium",
					ProfilesFile:   "/tmp/usage.yaml",
				},
				CI: &config.CIConfig{
					GitHub: config.CIToken{Token: "ghp_123"},
				},
			},
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Create temporary files if needed for the test
			if tt.name == "pricing and output configuration" {
				// Create temporary files that the test references
				tmpDir := t.TempDir()
				customPricingFile := tmpDir + "/custom.yaml"
				usageFile := tmpDir + "/usage.yaml"

				// Create empty files
				if err := os.WriteFile(customPricingFile, []byte(""), 0644); err != nil {
					t.Fatalf("failed to create custom pricing file: %v", err)
				}
				if err := os.WriteFile(usageFile, []byte(""), 0644); err != nil {
					t.Fatalf("failed to create usage file: %v", err)
				}

				// Replace paths in YAML with temp paths
				yaml := tt.yaml
				yaml = strings.ReplaceAll(yaml, "/tmp/custom.yaml", customPricingFile)
				yaml = strings.ReplaceAll(yaml, "/tmp/usage.yaml", usageFile)

				// Update expected config with temp paths
				want := tt.want
				if want != nil && want.Pricing != nil {
					want.Pricing.CustomPricingFile = customPricingFile
				}
				if want != nil && want.Usage != nil {
					want.Usage.ProfilesFile = usageFile
				}

				parser := config.NewParser()
				got, err := parser.ParseYAML([]byte(yaml))
				if (err != nil) != tt.wantErr {
					t.Errorf("ParseYAML() error = %v, wantErr %v", err, tt.wantErr)
					return
				}
				if !tt.wantErr {
					if !configEqual(got, want) {
						t.Errorf("ParseYAML() = %+v, want %+v", got, want)
					}
				}
				return
			}

			parser := config.NewParser()
			got, err := parser.ParseYAML([]byte(tt.yaml))
			if (err != nil) != tt.wantErr {
				t.Errorf("ParseYAML() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !tt.wantErr {
				if !configEqual(got, tt.want) {
					t.Errorf("ParseYAML() = %+v, want %+v", got, tt.want)
				}
			}
		})
	}
}

func TestParser_ParseJSON(t *testing.T) {
	json := `{
  "thresholds": {
    "default": {
      "monthly_increase": 500,
      "action": "fail"
    }
  }
}`
	parser := config.NewParser()
	config, err := parser.ParseJSON([]byte(json))
	if err != nil {
		t.Fatalf("ParseJSON() error = %v", err)
	}

	if config.Thresholds.Default.MonthlyIncrease != 500 {
		t.Errorf("Expected monthly_increase = 500, got %f", config.Thresholds.Default.MonthlyIncrease)
	}
	if config.Thresholds.Default.Action != "fail" {
		t.Errorf("Expected action = fail, got %s", config.Thresholds.Default.Action)
	}
}

func TestFindConfigFile(t *testing.T) {
	// Create a temporary directory structure.
	tmpDir := t.TempDir()
	subDir := filepath.Join(tmpDir, "sub", "dir")
	if err := os.MkdirAll(subDir, 0755); err != nil {
		t.Fatalf("Failed to create test directory: %v", err)
	}

	// Create config file in parent directory.
	configPath := filepath.Join(tmpDir, ".terraquote.yml")
	if err := os.WriteFile(configPath, []byte("{}"), 0644); err != nil {
		t.Fatalf("Failed to create test config file: %v", err)
	}

	// Find config from subdirectory.
	found := config.FindConfigFile(subDir)
	if found != configPath {
		t.Errorf("config.FindConfigFile() = %s, want %s", found, configPath)
	}
}

func TestLoadConfig(t *testing.T) {
	// Create a temporary config file.
	tmpDir := t.TempDir()
	configPath := filepath.Join(tmpDir, ".terraquote.yml")
	configYAML := `
thresholds:
  default:
    monthly_increase: 500
    action: fail
`
	if err := os.WriteFile(configPath, []byte(configYAML), 0644); err != nil {
		t.Fatalf("Failed to create test config file: %v", err)
	}

	// Load config.
	config, err := config.LoadConfig(configPath)
	if err != nil {
		t.Fatalf("config.LoadConfig() error = %v", err)
	}

	if config.Thresholds.Default.MonthlyIncrease != 500 {
		t.Errorf("Expected monthly_increase = 500, got %f", config.Thresholds.Default.MonthlyIncrease)
	}
}

func TestLoadConfig_EnvOverrides(t *testing.T) {
	// Set environment variables.
	os.Setenv("TERRAQUOTE_THRESHOLD_MONTHLY", "1000")
	os.Setenv("TERRAQUOTE_THRESHOLD_ACTION", "warn")
	os.Setenv("TERRAQUOTE_PRICING_CACHE_PATH", "/tmp/cache.db")
	os.Setenv("TERRAQUOTE_DEFAULT_PROVIDERS", "aws,gcp")
	os.Setenv("TERRAQUOTE_OUTPUT_FORMAT", "json")
	os.Setenv("TERRAQUOTE_USAGE_PROFILE", "high")
	defer func() {
		os.Unsetenv("TERRAQUOTE_THRESHOLD_MONTHLY")
		os.Unsetenv("TERRAQUOTE_THRESHOLD_ACTION")
		os.Unsetenv("TERRAQUOTE_PRICING_CACHE_PATH")
		os.Unsetenv("TERRAQUOTE_DEFAULT_PROVIDERS")
		os.Unsetenv("TERRAQUOTE_OUTPUT_FORMAT")
		os.Unsetenv("TERRAQUOTE_USAGE_PROFILE")
	}()

	// Load config (no file).
	config, err := config.LoadConfig("")
	if err != nil {
		t.Fatalf("config.LoadConfig() error = %v", err)
	}

	if config.Thresholds.Default.MonthlyIncrease != 1000 {
		t.Errorf("Expected monthly_increase = 1000 from env, got %f", config.Thresholds.Default.MonthlyIncrease)
	}
	if config.Thresholds.Default.Action != "warn" {
		t.Errorf("Expected action = warn from env, got %s", config.Thresholds.Default.Action)
	}

	if config.Pricing == nil || config.Pricing.CachePath != "/tmp/cache.db" {
		t.Errorf("Expected pricing cache path from env, got %+v", config.Pricing)
	}

	if len(config.Pricing.DefaultProviders) != 2 || config.Pricing.DefaultProviders[0] != "aws" || config.Pricing.DefaultProviders[1] != "gcp" {
		t.Errorf("Expected default providers from env, got %+v", config.Pricing.DefaultProviders)
	}

	if config.Output == nil || config.Output.DefaultFormat != "json" {
		t.Errorf("Expected output format from env, got %+v", config.Output)
	}

	if config.Usage == nil || config.Usage.DefaultProfile != "high" {
		t.Errorf("Expected usage profile from env, got %+v", config.Usage)
	}
}

// configEqual compares two Config structs for equality.
func configEqual(a, b *config.Config) bool {
	if a == nil && b == nil {
		return true
	}
	if a == nil || b == nil {
		return false
	}

	// Compare default threshold.
	if a.Thresholds.Default.MonthlyIncrease != b.Thresholds.Default.MonthlyIncrease {
		return false
	}
	if a.Thresholds.Default.PercentageIncrease != b.Thresholds.Default.PercentageIncrease {
		return false
	}
	if a.Thresholds.Default.Action != b.Thresholds.Default.Action {
		return false
	}
	if a.Thresholds.Default.BaselineFile != b.Thresholds.Default.BaselineFile {
		return false
	}

	// Compare environments.
	if len(a.Thresholds.Environments) != len(b.Thresholds.Environments) {
		return false
	}
	for k, v := range a.Thresholds.Environments {
		if bv, ok := b.Thresholds.Environments[k]; !ok || !thresholdRuleEqual(v, bv) {
			return false
		}
	}

	// Compare paths.
	if len(a.Thresholds.Paths) != len(b.Thresholds.Paths) {
		return false
	}
	for k, v := range a.Thresholds.Paths {
		if bv, ok := b.Thresholds.Paths[k]; !ok || !thresholdRuleEqual(v, bv) {
			return false
		}
	}

	// Compare Pricing.
	if !pricingEqual(a.Pricing, b.Pricing) {
		return false
	}

	// Compare Output.
	if !outputEqual(a.Output, b.Output) {
		return false
	}

	// Compare Usage.
	if !usageEqual(a.Usage, b.Usage) {
		return false
	}

	// Compare CI.
	if !ciEqual(a.CI, b.CI) {
		return false
	}

	return true
}

// thresholdRuleEqual compares two ThresholdRule structs for equality.
func thresholdRuleEqual(a, b config.ThresholdRule) bool {
	return a.MonthlyIncrease == b.MonthlyIncrease &&
		a.PercentageIncrease == b.PercentageIncrease &&
		a.Action == b.Action &&
		a.BaselineFile == b.BaselineFile
}

func pricingEqual(a, b *config.PricingConfig) bool {
	if a == nil && b == nil {
		return true
	}
	if a == nil || b == nil {
		return false
	}
	if a.CachePath != b.CachePath ||
		a.AutoSync != b.AutoSync ||
		a.SyncInterval != b.SyncInterval ||
		a.CustomPricingFile != b.CustomPricingFile {
		return false
	}
	if len(a.DefaultProviders) != len(b.DefaultProviders) {
		return false
	}
	for i := range a.DefaultProviders {
		if a.DefaultProviders[i] != b.DefaultProviders[i] {
			return false
		}
	}
	return true
}

func outputEqual(a, b *config.OutputConfig) bool {
	if a == nil && b == nil {
		return true
	}
	if a == nil || b == nil {
		return false
	}
	return a.DefaultFormat == b.DefaultFormat &&
		a.DefaultCurrency == b.DefaultCurrency &&
		a.ShowDetails == b.ShowDetails &&
		a.OutputFile == b.OutputFile
}

func usageEqual(a, b *config.UsageConfig) bool {
	if a == nil && b == nil {
		return true
	}
	if a == nil || b == nil {
		return false
	}
	return a.DefaultProfile == b.DefaultProfile &&
		a.ProfilesFile == b.ProfilesFile
}

func ciEqual(a, b *config.CIConfig) bool {
	if a == nil && b == nil {
		return true
	}
	if a == nil || b == nil {
		return false
	}
	return a.GitHub.Token == b.GitHub.Token &&
		a.GitLab.Token == b.GitLab.Token &&
		a.AzureDevOps.Token == b.AzureDevOps.Token &&
		a.Bitbucket.Token == b.Bitbucket.Token
}
