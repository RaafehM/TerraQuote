package main

import (
	"testing"
)

func TestPricingCommands(t *testing.T) {
	// Test that commands are registered.
	if pricingCmd == nil {
		t.Fatal("pricingCmd is nil")
	}

	// Import commands for custom pricing data.
	if importCurCmd == nil {
		t.Fatal("importCurCmd is nil")
	}

	if importAzureCmd == nil {
		t.Fatal("importAzureCmd is nil")
	}

	if importGCPCmd == nil {
		t.Fatal("importGCPCmd is nil")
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
