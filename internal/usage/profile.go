// Package usage provides usage-based cost modeling functionality.
// It supports parsing usage profiles, calculating usage costs, and comparing scenarios.
package usage

// Profile represents a usage profile containing usage assumptions for different resource types.
type Profile struct {
	// ResourceTypes maps resource type names to their usage values.
	// For example: "aws_s3_bucket" -> {"storage_gb": 100, "put_requests": 10000}
	ResourceTypes map[string]map[string]float64
}

// UsageProfile represents a collection of named profiles.
//
//nolint:revive // Stutter is acceptable for clarity in package name
type UsageProfile struct {
	// Profiles maps profile names to their usage assumptions.
	Profiles map[string]*Profile
}

// GetProfile returns the profile with the given name, or nil if not found.
func (up *UsageProfile) GetProfile(name string) *Profile {
	if up == nil || up.Profiles == nil {
		return nil
	}
	return up.Profiles[name]
}

// HasProfile returns true if the profile with the given name exists.
func (up *UsageProfile) HasProfile(name string) bool {
	return up.GetProfile(name) != nil
}

// GetUsageValue returns the usage value for a given resource type and usage key.
// Returns 0 if not found.
func (p *Profile) GetUsageValue(resourceType, usageKey string) float64 {
	if p == nil || p.ResourceTypes == nil {
		return 0
	}
	resourceUsage, ok := p.ResourceTypes[resourceType]
	if !ok {
		return 0
	}
	value, ok := resourceUsage[usageKey]
	if !ok {
		return 0
	}
	return value
}
