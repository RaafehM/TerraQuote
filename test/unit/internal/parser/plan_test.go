//go:build unit
// +build unit

package parser_test

import (
	"encoding/json"
	"testing"

	"github.com/raafeh/terraquote/internal/parser"
)

func TestPlanJSONUnmarshal(t *testing.T) {
	tests := []struct {
		name      string
		jsonData  string
		wantErr   bool
		checkFunc func(*testing.T, *parser.Plan)
	}{
		{
			name: "valid plan format 0.1",
			jsonData: `{
				"format_version": "0.1",
				"terraform_version": "1.5.0",
				"resource_changes": []
			}`,
			wantErr: false,
			checkFunc: func(t *testing.T, plan *parser.Plan) {
				if plan.FormatVersion != "0.1" {
					t.Errorf("FormatVersion = %v, want 0.1", plan.FormatVersion)
				}
				if plan.TerraformVersion != "1.5.0" {
					t.Errorf("TerraformVersion = %v, want 1.5.0", plan.TerraformVersion)
				}
			},
		},
		{
			name: "valid plan format 0.2",
			jsonData: `{
				"format_version": "0.2",
				"terraform_version": "1.6.0",
				"resource_changes": []
			}`,
			wantErr: false,
			checkFunc: func(t *testing.T, plan *parser.Plan) {
				if plan.FormatVersion != "0.2" {
					t.Errorf("FormatVersion = %v, want 0.2", plan.FormatVersion)
				}
			},
		},
		{
			name: "plan with resource changes",
			jsonData: `{
				"format_version": "0.1",
				"resource_changes": [
					{
						"address": "aws_instance.example",
						"type": "aws_instance",
						"name": "example",
						"change": {
							"actions": ["create"],
							"after": {"instance_type": "t3.micro"}
						}
					}
				]
			}`,
			wantErr: false,
			checkFunc: func(t *testing.T, plan *parser.Plan) {
				if len(plan.ResourceChanges) != 1 {
					t.Fatalf("ResourceChanges length = %v, want 1", len(plan.ResourceChanges))
				}
				rc := plan.ResourceChanges[0]
				if rc.Address != "aws_instance.example" {
					t.Errorf("Address = %v, want aws_instance.example", rc.Address)
				}
				if rc.Type != "aws_instance" {
					t.Errorf("Type = %v, want aws_instance", rc.Type)
				}
				if len(rc.Change.Actions) != 1 || rc.Change.Actions[0] != "create" {
					t.Errorf("Actions = %v, want [create]", rc.Change.Actions)
				}
			},
		},
		{
			name: "plan with planned values",
			jsonData: `{
				"format_version": "0.1",
				"planned_values": {
					"root_module": {
						"resources": [
							{
								"address": "aws_instance.example",
								"type": "aws_instance",
								"name": "example"
							}
						]
					}
				}
			}`,
			wantErr: false,
			checkFunc: func(t *testing.T, plan *parser.Plan) {
				if plan.PlannedValues == nil {
					t.Fatal("PlannedValues is nil")
				}
				if plan.PlannedValues.RootModule == nil {
					t.Fatal("RootModule is nil")
				}
				if len(plan.PlannedValues.RootModule.Resources) != 1 {
					t.Errorf("Resources length = %v, want 1", len(plan.PlannedValues.RootModule.Resources))
				}
			},
		},
		{
			name: "plan with multiple actions (replace)",
			jsonData: `{
				"format_version": "0.1",
				"resource_changes": [
					{
						"address": "aws_instance.example",
						"type": "aws_instance",
						"change": {
							"actions": ["create", "delete"],
							"before": {"instance_type": "t2.micro"},
							"after": {"instance_type": "t3.micro"}
						}
					}
				]
			}`,
			wantErr: false,
			checkFunc: func(t *testing.T, plan *parser.Plan) {
				rc := plan.ResourceChanges[0]
				if len(rc.Change.Actions) != 2 {
					t.Errorf("Actions length = %v, want 2", len(rc.Change.Actions))
				}
			},
		},
		{
			name: "invalid JSON",
			jsonData: `{
				"format_version": "0.1",
				invalid json
			}`,
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var plan parser.Plan
			err := json.Unmarshal([]byte(tt.jsonData), &plan)

			if tt.wantErr {
				if err == nil {
					t.Error("expected error but got none")
				}
				return
			}

			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if tt.checkFunc != nil {
				tt.checkFunc(t, &plan)
			}
		})
	}
}

func TestChangeActions(t *testing.T) {
	tests := []struct {
		name   string
		change parser.Change
		want   []string
	}{
		{
			name: "create action",
			change: parser.Change{
				Actions: []string{"create"},
			},
			want: []string{"create"},
		},
		{
			name: "update action",
			change: parser.Change{
				Actions: []string{"update"},
			},
			want: []string{"update"},
		},
		{
			name: "delete action",
			change: parser.Change{
				Actions: []string{"delete"},
			},
			want: []string{"delete"},
		},
		{
			name: "replace action",
			change: parser.Change{
				Actions: []string{"create", "delete"},
			},
			want: []string{"create", "delete"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if len(tt.change.Actions) != len(tt.want) {
				t.Errorf("Actions length = %v, want %v", len(tt.change.Actions), len(tt.want))
			}
			for i, action := range tt.change.Actions {
				if action != tt.want[i] {
					t.Errorf("Actions[%d] = %v, want %v", i, action, tt.want[i])
				}
			}
		})
	}
}
