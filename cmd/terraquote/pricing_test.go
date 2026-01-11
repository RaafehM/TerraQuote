package main

import (
	"testing"
)

func TestPricingCommands(t *testing.T) {
	// Test that commands are registered.
	if pricingCmd == nil {
		t.Fatal("pricingCmd is nil")
	}

	if syncCmd == nil {
		t.Fatal("syncCmd is nil")
	}

	if statusCmd == nil {
		t.Fatal("statusCmd is nil")
	}

	if downloadCmd == nil {
		t.Fatal("downloadCmd is nil")
	}

	if uploadCmd == nil {
		t.Fatal("uploadCmd is nil")
	}
}

func TestRootCommand(t *testing.T) {
	if rootCmd == nil {
		t.Fatal("rootCmd is nil")
	}

	if rootCmd.Use != "terraquote" {
		t.Errorf("rootCmd.Use = %q, want 'terraquote'", rootCmd.Use)
	}
}
