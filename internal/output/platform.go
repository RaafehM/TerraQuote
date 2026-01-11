// Package output provides output formatting functionality for cost estimates.
package output

import (
	"fmt"
	"os"

	"github.com/raafeh/terraquote/internal/threshold"
)

// Platform represents a CI/CD platform.
type Platform string

const (
	// PlatformGitHub represents GitHub Actions.
	PlatformGitHub Platform = "github"
	// PlatformGitLab represents GitLab CI.
	PlatformGitLab Platform = "gitlab"
	// PlatformAzureDevOps represents Azure DevOps.
	PlatformAzureDevOps Platform = "azure-devops"
	// PlatformBitbucket represents Bitbucket Pipelines.
	PlatformBitbucket Platform = "bitbucket"
	// PlatformJenkins represents Jenkins.
	PlatformJenkins Platform = "jenkins"
	// PlatformUnknown represents an unknown platform.
	PlatformUnknown Platform = "unknown"
)

// DetectPlatform detects the CI/CD platform from environment variables.
// It checks for platform-specific environment variables in order of preference.
func DetectPlatform() Platform {
	// Check for GitHub Actions.
	if os.Getenv("GITHUB_ACTIONS") == "true" {
		return PlatformGitHub
	}

	// Check for GitLab CI.
	if os.Getenv("GITLAB_CI") == "true" {
		return PlatformGitLab
	}

	// Check for Azure DevOps.
	if os.Getenv("SYSTEM_TEAMFOUNDATIONCOLLECTIONURI") != "" {
		return PlatformAzureDevOps
	}

	// Check for Bitbucket Pipelines.
	if os.Getenv("BITBUCKET_BUILD_NUMBER") != "" {
		return PlatformBitbucket
	}

	// Check for Jenkins.
	if os.Getenv("JENKINS_URL") != "" {
		return PlatformJenkins
	}

	return PlatformUnknown
}

// PlatformFormatter is an interface for platform-specific formatters.
type PlatformFormatter interface {
	Formatter
	SetSignificantChanges(changes []SignificantChange)
	SetThresholdEvaluation(eval *threshold.Evaluation, override *OverrideStatus)
}

// GetFormatter returns the appropriate formatter for the given platform.
func GetFormatter(platform Platform) (PlatformFormatter, error) {
	switch platform {
	case PlatformGitHub:
		return NewGitHubFormatter(), nil
	case PlatformGitLab:
		return NewGitLabFormatter(), nil
	case PlatformAzureDevOps:
		return NewAzureDevOpsFormatter(), nil
	case PlatformBitbucket:
		return NewBitbucketFormatter(), nil
	case PlatformJenkins:
		return NewJenkinsFormatter(), nil
	default:
		return nil, fmt.Errorf("unsupported platform: %s", platform)
	}
}

// GetFormatterForPlatform returns a formatter for the specified platform string.
func GetFormatterForPlatform(platformStr string) (PlatformFormatter, error) {
	platform := Platform(platformStr)
	return GetFormatter(platform)
}

// GetFormatterAuto detects the platform and returns the appropriate formatter.
func GetFormatterAuto() (PlatformFormatter, Platform, error) {
	platform := DetectPlatform()
	if platform == PlatformUnknown {
		// Default to GitHub format if platform cannot be detected.
		platform = PlatformGitHub
	}
	formatter, err := GetFormatter(platform)
	if err != nil {
		return nil, platform, err
	}
	return formatter, platform, nil
}
