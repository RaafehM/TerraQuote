package version

import "testing"

func TestGet(t *testing.T) {
	Version = "v1.2.3"
	Commit = "abcdef"
	BuildDate = "2025-01-10T12:00:00"

	info := Get()

	if info.Version != "v1.2.3" {
		t.Errorf("Version = %s, want v1.2.3", info.Version)
	}
	if info.Commit != "abcdef" {
		t.Errorf("Commit = %s, want abcdef", info.Commit)
	}
	if info.BuildDate != "2025-01-10T12:00:00" {
		t.Errorf("BuildDate = %s, want 2025-01-10T12:00:00", info.BuildDate)
	}
}

func TestString(t *testing.T) {
	Version = "v0.0.1"
	Commit = "1234567"
	BuildDate = "2025-01-10T12:00:00"

	got := String()
	want := "v0.0.1 (1234567) built 2025-01-10T12:00:00"
	if got != want {
		t.Errorf("String() = %q, want %q", got, want)
	}
}
