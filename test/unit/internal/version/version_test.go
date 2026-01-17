//go:build unit
// +build unit

package version_test

import (
	"testing"

	"github.com/raafeh/terraquote/internal/version"
)

func TestGet(t *testing.T) {
	version.Version = "v1.2.3"
	version.Commit = "abcdef"
	version.BuildDate = "2025-01-10T12:00:00"

	info := version.Get()

	if info.Version != "v1.2.3" {
		t.Errorf("version.Version = %s, want v1.2.3", info.Version)
	}
	if info.Commit != "abcdef" {
		t.Errorf("version.Commit = %s, want abcdef", info.Commit)
	}
	if info.BuildDate != "2025-01-10T12:00:00" {
		t.Errorf("version.BuildDate = %s, want 2025-01-10T12:00:00", info.BuildDate)
	}
}

func TestString(t *testing.T) {
	version.Version = "v0.0.1"
	version.Commit = "1234567"
	version.BuildDate = "2025-01-10T12:00:00"

	got := version.String()
	want := "v0.0.1 (1234567) built 2025-01-10T12:00:00"
	if got != want {
		t.Errorf("version.String() = %q, want %q", got, want)
	}
}
