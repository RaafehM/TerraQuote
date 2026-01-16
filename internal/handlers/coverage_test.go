package handlers

import (
	"strings"
	"testing"
)

func TestNewCoverageTracker(t *testing.T) {
	tracker := NewCoverageTracker()

	if tracker == nil {
		t.Fatal("NewCoverageTracker() returned nil")
	}

	if tracker.totalResources != 0 {
		t.Errorf("totalResources = %v, want 0", tracker.totalResources)
	}

	if len(tracker.supported) != 0 {
		t.Errorf("supported map length = %v, want 0", len(tracker.supported))
	}

	if len(tracker.unsupported) != 0 {
		t.Errorf("unsupported map length = %v, want 0", len(tracker.unsupported))
	}
}

func TestCoverageTracker_TrackResource(t *testing.T) {
	tracker := NewCoverageTracker()

	// Track supported resources.
	tracker.TrackResource("aws_instance", true)
	tracker.TrackResource("aws_instance", true)
	tracker.TrackResource("aws_s3_bucket", true)

	// Track unsupported resources.
	tracker.TrackResource("aws_custom_resource", false)
	tracker.TrackResource("aws_custom_resource", false)
	tracker.TrackResource("azurerm_custom_resource", false)

	if tracker.totalResources != 6 {
		t.Errorf("totalResources = %v, want 6", tracker.totalResources)
	}

	if tracker.supported["aws_instance"] != 2 {
		t.Errorf("supported[aws_instance] = %v, want 2", tracker.supported["aws_instance"])
	}

	if tracker.supported["aws_s3_bucket"] != 1 {
		t.Errorf("supported[aws_s3_bucket] = %v, want 1", tracker.supported["aws_s3_bucket"])
	}

	if tracker.unsupported["aws_custom_resource"] != 2 {
		t.Errorf("unsupported[aws_custom_resource] = %v, want 2", tracker.unsupported["aws_custom_resource"])
	}

	if tracker.unsupported["azurerm_custom_resource"] != 1 {
		t.Errorf("unsupported[azurerm_custom_resource] = %v, want 1", tracker.unsupported["azurerm_custom_resource"])
	}
}

func TestCoverageTracker_CalculateCoverage(t *testing.T) {
	tests := []struct {
		name           string
		trackResources func(*CoverageTracker)
		wantCoverage   float64
	}{
		{
			name: "all supported",
			trackResources: func(ct *CoverageTracker) {
				ct.TrackResource("aws_instance", true)
				ct.TrackResource("aws_s3_bucket", true)
			},
			wantCoverage: 100.0,
		},
		{
			name: "all unsupported",
			trackResources: func(ct *CoverageTracker) {
				ct.TrackResource("aws_custom", false)
				ct.TrackResource("azurerm_custom", false)
			},
			wantCoverage: 0.0,
		},
		{
			name: "half supported",
			trackResources: func(ct *CoverageTracker) {
				ct.TrackResource("aws_instance", true)
				ct.TrackResource("aws_custom", false)
			},
			wantCoverage: 50.0,
		},
		{
			name: "one third supported",
			trackResources: func(ct *CoverageTracker) {
				ct.TrackResource("aws_instance", true)
				ct.TrackResource("aws_custom", false)
				ct.TrackResource("azurerm_custom", false)
			},
			wantCoverage: 33.33333333333333, // 1/3 * 100 (approximate)
		},
		{
			name:           "no resources",
			trackResources: func(ct *CoverageTracker) {},
			wantCoverage:   0.0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tracker := NewCoverageTracker()
			tt.trackResources(tracker)

			coverage := tracker.CalculateCoverage()
			// Use approximate comparison for floating point values.
			diff := coverage - tt.wantCoverage
			if diff < 0 {
				diff = -diff
			}
			if diff > 0.0001 {
				t.Errorf("CalculateCoverage() = %v, want %v (diff: %v)", coverage, tt.wantCoverage, diff)
			}
		})
	}
}

func TestCoverageTracker_GenerateReport(t *testing.T) {
	tracker := NewCoverageTracker()

	// Track some resources.
	tracker.TrackResource("aws_instance", true)
	tracker.TrackResource("aws_instance", true)
	tracker.TrackResource("aws_s3_bucket", true)
	tracker.TrackResource("aws_custom", false)
	tracker.TrackResource("azurerm_vm", true)
	tracker.TrackResource("azurerm_custom", false)

	report := tracker.GenerateReport()

	if report == nil {
		t.Fatal("GenerateReport() returned nil")
	}

	if report.TotalResources != 6 {
		t.Errorf("TotalResources = %v, want 6", report.TotalResources)
	}

	if report.SupportedCount != 4 {
		t.Errorf("SupportedCount = %v, want 4", report.SupportedCount)
	}

	if report.UnsupportedCount != 2 {
		t.Errorf("UnsupportedCount = %v, want 2", report.UnsupportedCount)
	}

	expectedCoverage := (4.0 / 6.0) * 100.0
	diff := report.CoveragePercentage - expectedCoverage
	if diff < 0 {
		diff = -diff
	}
	if diff > 0.0001 {
		t.Errorf("CoveragePercentage = %v, want %v (diff: %v)", report.CoveragePercentage, expectedCoverage, diff)
	}

	// Check supported types.
	if len(report.SupportedTypes) != 3 {
		t.Errorf("SupportedTypes length = %v, want 3", len(report.SupportedTypes))
	}

	// Check unsupported types.
	if len(report.UnsupportedTypes) != 2 {
		t.Errorf("UnsupportedTypes length = %v, want 2", len(report.UnsupportedTypes))
	}

	// Check provider breakdown.
	if len(report.ProviderBreakdown) != 2 {
		t.Errorf("ProviderBreakdown length = %v, want 2", len(report.ProviderBreakdown))
	}

	awsCoverage, ok := report.ProviderBreakdown["aws"]
	if !ok {
		t.Fatal("ProviderBreakdown missing 'aws'")
	}

	if awsCoverage.Total != 4 {
		t.Errorf("aws.Total = %v, want 4", awsCoverage.Total)
	}

	if awsCoverage.Supported != 3 {
		t.Errorf("aws.Supported = %v, want 3", awsCoverage.Supported)
	}

	if awsCoverage.Unsupported != 1 {
		t.Errorf("aws.Unsupported = %v, want 1", awsCoverage.Unsupported)
	}

	azurermCoverage, ok := report.ProviderBreakdown["azurerm"]
	if !ok {
		t.Fatal("ProviderBreakdown missing 'azurerm'")
	}

	if azurermCoverage.Total != 2 {
		t.Errorf("azurerm.Total = %v, want 2", azurermCoverage.Total)
	}

	if azurermCoverage.Supported != 1 {
		t.Errorf("azurerm.Supported = %v, want 1", azurermCoverage.Supported)
	}

	if azurermCoverage.Unsupported != 1 {
		t.Errorf("azurerm.Unsupported = %v, want 1", azurermCoverage.Unsupported)
	}
}

func TestExtractProvider(t *testing.T) {
	tests := []struct {
		name         string
		resourceType string
		want         string
	}{
		{
			name:         "aws resource",
			resourceType: "aws_instance",
			want:         "aws",
		},
		{
			name:         "azurerm resource",
			resourceType: "azurerm_virtual_machine",
			want:         "azurerm",
		},
		{
			name:         "google resource",
			resourceType: "google_compute_instance",
			want:         "google",
		},
		{
			name:         "resource with underscore in name",
			resourceType: "aws_ec2_instance",
			want:         "aws",
		},
		{
			name:         "no underscore",
			resourceType: "unknown",
			want:         "unknown",
		},
		{
			name:         "empty string",
			resourceType: "",
			want:         "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := extractProvider(tt.resourceType)
			if got != tt.want {
				t.Errorf("extractProvider(%q) = %q, want %q", tt.resourceType, got, tt.want)
			}
		})
	}
}

func TestFormatReport(t *testing.T) {
	tracker := NewCoverageTracker()
	tracker.TrackResource("aws_instance", true)
	tracker.TrackResource("aws_s3_bucket", true)
	tracker.TrackResource("aws_custom", false)

	report := tracker.GenerateReport()
	formatted := FormatReport(report)

	// Check that formatted output contains expected information.
	if !strings.Contains(formatted, "Resource Coverage Report") {
		t.Error("FormatReport() output missing 'Resource Coverage Report'")
	}

	if !strings.Contains(formatted, "Total Resources: 3") {
		t.Error("FormatReport() output missing total resources count")
	}

	if !strings.Contains(formatted, "Supported: 2") {
		t.Error("FormatReport() output missing supported count")
	}

	if !strings.Contains(formatted, "Unsupported: 1") {
		t.Error("FormatReport() output missing unsupported count")
	}

	if !strings.Contains(formatted, "aws_instance") {
		t.Error("FormatReport() output missing supported resource type")
	}

	if !strings.Contains(formatted, "aws_custom") {
		t.Error("FormatReport() output missing unsupported resource type")
	}

	if !strings.Contains(formatted, "Coverage by Provider") {
		t.Error("FormatReport() output missing provider breakdown")
	}
}

func TestCoverageTracker_EmptyReport(t *testing.T) {
	tracker := NewCoverageTracker()
	report := tracker.GenerateReport()

	if report == nil {
		t.Fatal("GenerateReport() returned nil")
	}

	if report.TotalResources != 0 {
		t.Errorf("TotalResources = %v, want 0", report.TotalResources)
	}

	if report.SupportedCount != 0 {
		t.Errorf("SupportedCount = %v, want 0", report.SupportedCount)
	}

	if report.UnsupportedCount != 0 {
		t.Errorf("UnsupportedCount = %v, want 0", report.UnsupportedCount)
	}

	if report.CoveragePercentage != 0.0 {
		t.Errorf("CoveragePercentage = %v, want 0.0", report.CoveragePercentage)
	}

	if len(report.SupportedTypes) != 0 {
		t.Errorf("SupportedTypes length = %v, want 0", len(report.SupportedTypes))
	}

	if len(report.UnsupportedTypes) != 0 {
		t.Errorf("UnsupportedTypes length = %v, want 0", len(report.UnsupportedTypes))
	}
}
