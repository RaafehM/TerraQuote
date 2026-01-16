//go:build integration
// +build integration

package integration

import (
	"testing"

	"github.com/raafeh/terraquote/internal/parser"
)

func TestEstimate_SimplePlan(t *testing.T) {
	helper := NewTestHelper(t)
	defer helper.Cleanup()

	planFile := helper.CreateTestPlanFile(t, "plan.json", MinimalPlanJSON())

	plan, err := parser.ParsePlanFile(planFile)
	if err != nil {
		t.Fatalf("ParsePlanFile() error = %v", err)
	}

	if plan == nil {
		t.Fatal("ParsePlanFile() returned nil plan")
	}

	if plan.FormatVersion != "0.2" {
		t.Errorf("FormatVersion = %v, want 0.2", plan.FormatVersion)
	}

	if len(plan.ResourceChanges) != 1 {
		t.Errorf("ResourceChanges length = %v, want 1", len(plan.ResourceChanges))
	}
}

func TestEstimate_MultipleResources(t *testing.T) {
	helper := NewTestHelper(t)
	defer helper.Cleanup()

	planFile := helper.CreateTestPlanFile(t, "plan.json", PlanWithMultipleResources())

	plan, err := parser.ParsePlanFile(planFile)
	if err != nil {
		t.Fatalf("ParsePlanFile() error = %v", err)
	}

	if plan == nil {
		t.Fatal("ParsePlanFile() returned nil plan")
	}

	if len(plan.ResourceChanges) != 2 {
		t.Errorf("ResourceChanges length = %v, want 2", len(plan.ResourceChanges))
	}
}

func TestEstimate_InvalidPlan(t *testing.T) {
	helper := NewTestHelper(t)
	defer helper.Cleanup()

	invalidPlan := `{"invalid": "plan"}`
	planFile := helper.CreateTestPlanFile(t, "invalid.json", invalidPlan)

	_, err := parser.ParsePlanFile(planFile)
	if err == nil {
		t.Error("ParsePlanFile() expected error for invalid plan")
	}
}
