package parser

import (
	"testing"
)

func TestExtractResourceChanges(t *testing.T) {
	tests := []struct {
		name      string
		plan      *Plan
		wantLen   int
		wantErr   bool
		checkFunc func(*testing.T, []ResourceChange)
	}{
		{
			name: "plan with resource changes",
			plan: &Plan{
				FormatVersion: "0.1",
				ResourceChanges: []ResourceChange{
					{
						Address: "aws_instance.example",
						Type:    "aws_instance",
						Change: Change{
							Actions: []string{"create"},
						},
					},
					{
						Address: "aws_s3_bucket.storage",
						Type:    "aws_s3_bucket",
						Change: Change{
							Actions: []string{"create"},
						},
					},
				},
			},
			wantLen: 2,
			wantErr: false,
			checkFunc: func(t *testing.T, changes []ResourceChange) {
				if changes[0].Address != "aws_instance.example" {
					t.Errorf("First change address = %v, want aws_instance.example", changes[0].Address)
				}
				if changes[1].Address != "aws_s3_bucket.storage" {
					t.Errorf("Second change address = %v, want aws_s3_bucket.storage", changes[1].Address)
				}
			},
		},
		{
			name: "plan with no resource changes",
			plan: &Plan{
				FormatVersion:   "0.1",
				ResourceChanges: []ResourceChange{},
			},
			wantLen: 0,
			wantErr: false,
		},
		{
			name:    "nil plan",
			plan:    nil,
			wantLen: 0,
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			changes := ExtractResourceChanges(tt.plan)

			if len(changes) != tt.wantLen {
				t.Errorf("ExtractResourceChanges() length = %v, want %v", len(changes), tt.wantLen)
			}

			if tt.checkFunc != nil {
				tt.checkFunc(t, changes)
			}
		})
	}
}

func TestParseResourceAddress(t *testing.T) {
	tests := []struct {
		name         string
		address      string
		wantProvider string
		wantType     string
		wantErr      bool
	}{
		{
			name:         "simple AWS resource",
			address:      "aws_instance.example",
			wantProvider: "aws",
			wantType:     "aws_instance",
			wantErr:      false,
		},
		{
			name:         "simple Azure resource",
			address:      "azurerm_virtual_machine.vm",
			wantProvider: "azurerm",
			wantType:     "azurerm_virtual_machine",
			wantErr:      false,
		},
		{
			name:         "simple GCP resource",
			address:      "google_compute_instance.instance",
			wantProvider: "google",
			wantType:     "google_compute_instance",
			wantErr:      false,
		},
		{
			name:         "module resource AWS",
			address:      "module.vpc.aws_instance.web",
			wantProvider: "aws",
			wantType:     "aws_instance",
			wantErr:      false,
		},
		{
			name:         "nested module resource",
			address:      "module.vpc.module.subnet.aws_instance.app",
			wantProvider: "aws",
			wantType:     "aws_instance",
			wantErr:      false,
		},
		{
			name:    "empty address",
			address: "",
			wantErr: true,
		},
		{
			name:    "invalid address format",
			address: "invalid",
			wantErr: true,
		},
		{
			name:    "address without resource type",
			address: "module.example",
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			provider, resourceType, err := ParseResourceAddress(tt.address)

			if tt.wantErr {
				if err == nil {
					t.Error("expected error but got none")
				}
				return
			}

			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if provider != tt.wantProvider {
				t.Errorf("ParseResourceAddress() provider = %v, want %v", provider, tt.wantProvider)
			}

			if resourceType != tt.wantType {
				t.Errorf("ParseResourceAddress() resourceType = %v, want %v", resourceType, tt.wantType)
			}
		})
	}
}

func TestIsCreateAction(t *testing.T) {
	tests := []struct {
		name    string
		actions []string
		want    bool
	}{
		{
			name:    "create action",
			actions: []string{"create"},
			want:    true,
		},
		{
			name:    "create in multiple actions",
			actions: []string{"create", "delete"},
			want:    true,
		},
		{
			name:    "no create action",
			actions: []string{"update"},
			want:    false,
		},
		{
			name:    "empty actions",
			actions: []string{},
			want:    false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := IsCreateAction(tt.actions); got != tt.want {
				t.Errorf("IsCreateAction() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestIsUpdateAction(t *testing.T) {
	tests := []struct {
		name    string
		actions []string
		want    bool
	}{
		{
			name:    "update action",
			actions: []string{"update"},
			want:    true,
		},
		{
			name:    "update in multiple actions",
			actions: []string{"create", "update"},
			want:    true,
		},
		{
			name:    "no update action",
			actions: []string{"create"},
			want:    false,
		},
		{
			name:    "empty actions",
			actions: []string{},
			want:    false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := IsUpdateAction(tt.actions); got != tt.want {
				t.Errorf("IsUpdateAction() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestIsDeleteAction(t *testing.T) {
	tests := []struct {
		name    string
		actions []string
		want    bool
	}{
		{
			name:    "delete action",
			actions: []string{"delete"},
			want:    true,
		},
		{
			name:    "delete in multiple actions",
			actions: []string{"create", "delete"},
			want:    true,
		},
		{
			name:    "no delete action",
			actions: []string{"create"},
			want:    false,
		},
		{
			name:    "empty actions",
			actions: []string{},
			want:    false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := IsDeleteAction(tt.actions); got != tt.want {
				t.Errorf("IsDeleteAction() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestIsReplaceAction(t *testing.T) {
	tests := []struct {
		name    string
		actions []string
		want    bool
	}{
		{
			name:    "replace action (create and delete)",
			actions: []string{"create", "delete"},
			want:    true,
		},
		{
			name:    "replace action (delete and create)",
			actions: []string{"delete", "create"},
			want:    true,
		},
		{
			name:    "only create",
			actions: []string{"create"},
			want:    false,
		},
		{
			name:    "only delete",
			actions: []string{"delete"},
			want:    false,
		},
		{
			name:    "update action",
			actions: []string{"update"},
			want:    false,
		},
		{
			name:    "empty actions",
			actions: []string{},
			want:    false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := IsReplaceAction(tt.actions); got != tt.want {
				t.Errorf("IsReplaceAction() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestIsNoOpAction(t *testing.T) {
	tests := []struct {
		name    string
		actions []string
		want    bool
	}{
		{
			name:    "no-op action",
			actions: []string{"no-op"},
			want:    true,
		},
		{
			name:    "multiple no-op actions",
			actions: []string{"no-op", "no-op"},
			want:    true,
		},
		{
			name:    "empty actions",
			actions: []string{},
			want:    true,
		},
		{
			name:    "create action",
			actions: []string{"create"},
			want:    false,
		},
		{
			name:    "mixed actions",
			actions: []string{"no-op", "create"},
			want:    false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := IsNoOpAction(tt.actions); got != tt.want {
				t.Errorf("IsNoOpAction() = %v, want %v", got, tt.want)
			}
		})
	}
}
