package version

// Info represents build metadata for the terraquote binary.
// Values are injected at build time via ldflags.
type Info struct {
	// Version is the semantic version of the build (e.g., v1.2.3).
	Version string

	// Commit is the short git commit hash associated with the build.
	Commit string

	// BuildDate is the build timestamp in ISO8601 format.
	BuildDate string
}

// Default values when ldflags are not provided.
var (
	// Version is the semantic version of the binary (set via ldflags).
	Version = "dev"

	// Commit is the git commit hash of the build (set via ldflags).
	Commit = "unknown"

	// BuildDate is the build timestamp (set via ldflags).
	BuildDate = ""
)

// Get returns the build metadata for the current binary.
func Get() Info {
	return Info{
		Version:   Version,
		Commit:    Commit,
		BuildDate: BuildDate,
	}
}

// String returns a human-readable representation of the build metadata.
func String() string {
	info := Get()
	result := info.Version
	if info.Commit != "" {
		result += " (" + info.Commit + ")"
	}
	if info.BuildDate != "" {
		result += " built " + info.BuildDate
	}
	return result
}
