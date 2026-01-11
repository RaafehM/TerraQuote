package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestParser_ParseYAML(t *testing.T) {
	tests := []struct {
		name    string
		yaml    string
		want    *Config
		wantErr bool
	}{
		{
			name: "empty config",
			yaml: "{}",
			want: &Config{
				Thresholds: ThresholdConfig{
					Environments: make(map[string]ThresholdRule),
					Paths:        make(map[string]ThresholdRule),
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
			want: &Config{
				Thresholds: ThresholdConfig{
					Default: ThresholdRule{
						MonthlyIncrease: 500,
						Action:          "fail",
					},
					Environments: make(map[string]ThresholdRule),
					Paths:        make(map[string]ThresholdRule),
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
			want: &Config{
				Thresholds: ThresholdConfig{
					Default: ThresholdRule{
						MonthlyIncrease:   500,
						PercentageIncrease: 25,
						Action:           "fail",
					},
					Environments: map[string]ThresholdRule{
						"production": {
							MonthlyIncrease: 200,
							Action:          "fail",
						},
						"development": {
							MonthlyIncrease: 1000,
							Action:          "warn",
						},
					},
					Paths: map[string]ThresholdRule{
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
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			parser := NewParser()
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
	parser := NewParser()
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
	found := FindConfigFile(subDir)
	if found != configPath {
		t.Errorf("FindConfigFile() = %s, want %s", found, configPath)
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
	config, err := LoadConfig(configPath)
	if err != nil {
		t.Fatalf("LoadConfig() error = %v", err)
	}

	if config.Thresholds.Default.MonthlyIncrease != 500 {
		t.Errorf("Expected monthly_increase = 500, got %f", config.Thresholds.Default.MonthlyIncrease)
	}
}

func TestLoadConfig_EnvOverrides(t *testing.T) {
	// Set environment variables.
	os.Setenv("TERRAQUOTE_THRESHOLD_MONTHLY", "1000")
	os.Setenv("TERRAQUOTE_THRESHOLD_ACTION", "warn")
	defer func() {
		os.Unsetenv("TERRAQUOTE_THRESHOLD_MONTHLY")
		os.Unsetenv("TERRAQUOTE_THRESHOLD_ACTION")
	}()

	// Load config (no file).
	config, err := LoadConfig("")
	if err != nil {
		t.Fatalf("LoadConfig() error = %v", err)
	}

	if config.Thresholds.Default.MonthlyIncrease != 1000 {
		t.Errorf("Expected monthly_increase = 1000 from env, got %f", config.Thresholds.Default.MonthlyIncrease)
	}
	if config.Thresholds.Default.Action != "warn" {
		t.Errorf("Expected action = warn from env, got %s", config.Thresholds.Default.Action)
	}
}

// configEqual compares two Config structs for equality.
func configEqual(a, b *Config) bool {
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

	return true
}

// thresholdRuleEqual compares two ThresholdRule structs for equality.
func thresholdRuleEqual(a, b ThresholdRule) bool {
	return a.MonthlyIncrease == b.MonthlyIncrease &&
		a.PercentageIncrease == b.PercentageIncrease &&
		a.Action == b.Action &&
		a.BaselineFile == b.BaselineFile
}
