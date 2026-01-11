// Package jenkins provides Jenkins pipeline integration for cost estimation.
// Jenkins integration focuses on console output rather than PR comments.
package jenkins

import (
	"context"
	"fmt"
	"os"
)

// IsJenkins checks if the current environment is a Jenkins build.
// It checks for the JENKINS_URL environment variable.
func IsJenkins() bool {
	return os.Getenv("JENKINS_URL") != ""
}

// GetBuildURL returns the Jenkins build URL if available.
func GetBuildURL() string {
	jenkinsURL := os.Getenv("JENKINS_URL")
	buildURL := os.Getenv("BUILD_URL")
	if buildURL != "" {
		return buildURL
	}
	if jenkinsURL != "" {
		jobName := os.Getenv("JOB_NAME")
		buildNumber := os.Getenv("BUILD_NUMBER")
		if jobName != "" && buildNumber != "" {
			// Construct build URL
			return fmt.Sprintf("%s/job/%s/%s", jenkinsURL, jobName, buildNumber)
		}
	}
	return ""
}

// GetJobName returns the Jenkins job name if available.
func GetJobName() string {
	return os.Getenv("JOB_NAME")
}

// GetBuildNumber returns the Jenkins build number if available.
func GetBuildNumber() string {
	return os.Getenv("BUILD_NUMBER")
}

// Step represents a Jenkins pipeline step for cost estimation.
type Step struct {
	// ctx is the context for the step.
	ctx context.Context
}

// NewStep creates a new Jenkins pipeline step.
func NewStep(ctx context.Context) *Step {
	return &Step{
		ctx: ctx,
	}
}

// Log writes a log message to the Jenkins console.
// In Jenkins, this typically goes to stdout which is captured in the build log.
func (s *Step) Log(message string) {
	fmt.Println("[Cost Estimate] " + message)
}

// LogError writes an error message to the Jenkins console.
func (s *Step) LogError(message string) {
	fmt.Fprintf(os.Stderr, "[Cost Estimate] ERROR: %s\n", message)
}

// LogWarning writes a warning message to the Jenkins console.
func (s *Step) LogWarning(message string) {
	fmt.Println("[Cost Estimate] WARNING: " + message)
}

// LogSuccess writes a success message to the Jenkins console.
func (s *Step) LogSuccess(message string) {
	fmt.Println("[Cost Estimate] SUCCESS: " + message)
}
