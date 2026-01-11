# Free Resources Handlers Implementation Plan

**Status:** Not Started  
**Priority:** Medium  
**Epic:** Resource Handler Expansion  
**Location:** `docs/context/plans/resource-handlers/common/plan-free-resources-handlers.md`

## Overview

This plan covers implementation of handlers for free resources across AWS, Azure, and GCP. These resources incur no cost but should be marked as "supported" with $0 cost estimates to improve coverage reporting and prevent them from appearing in the "UnknownResources" list.

## Context

Many cloud resources are free (e.g., VPCs, security groups, IAM roles, resource groups). While they don't incur costs, they are frequently used in Terraform configurations. By implementing handlers for these resources that return $0 with `ConfidenceExact`, we:

1. Improve coverage reporting (these resources show as "supported")
2. Provide better user experience (no warnings for common free resources)
3. Demonstrate comprehensive resource support
4. Allow users to see all resources in cost reports (even if $0)

## Dependencies

- **Requires:** Core estimation framework (US-1.1)
- **Blocks:** None (can be developed incrementally)
- **Can parallel with:** All other handler implementations

## Implementation Approach

All free resource handlers should:
- Return `Cost: 0`
- Return `Confidence: ConfidenceExact`
- Return `Source: lookup.SourceBundled` (since no pricing lookup needed)
- Include `Details: "Free resource - no cost"` or similar descriptive message
- Use `NewBaseHandler()` with empty usage keys (no pricing lookup needed)

## Implementation Phases

### Phase 1: AWS Free Resources (High Priority)

#### Task 1.1: Networking Free Resources
- [ ] Create `internal/handlers/aws/vpc.go`
- [ ] Create `internal/handlers/aws/subnet.go`
- [ ] Create `internal/handlers/aws/internet_gateway.go`
- [ ] Create `internal/handlers/aws/route_table.go`
- [ ] Create `internal/handlers/aws/route.go`
- [ ] Create `internal/handlers/aws/route_table_association.go`
- [ ] Create `internal/handlers/aws/network_acl.go`
- [ ] Create `internal/handlers/aws/network_acl_rule.go`
- [ ] Create `internal/handlers/aws/vpc_dhcp_options.go`
- [ ] Create `internal/handlers/aws/vpc_dhcp_options_association.go`
- [ ] Create `internal/handlers/aws/vpc_peering_connection.go`
- [ ] Create `internal/handlers/aws/vpc_peering_connection_accepter.go`
- [ ] Create `internal/handlers/aws/network_interface.go`
- [ ] **Cost Calculation:** All return $0 with ConfidenceExact
- [ ] **Write Tests:** Unit tests for each handler
- [ ] **Run All Tests:** Verify all tests pass
- [ ] **Documentation:** Document that these are free resources

#### Task 1.2: Security Free Resources
- [ ] Create `internal/handlers/aws/security_group.go`
- [ ] Create `internal/handlers/aws/security_group_rule.go`
- [ ] Create `internal/handlers/aws/key_pair.go`
- [ ] **Cost Calculation:** All return $0 with ConfidenceExact
- [ ] **Write Tests:** Unit tests for each handler
- [ ] **Run All Tests:** Verify all tests pass
- [ ] **Documentation:** Document that these are free resources

#### Task 1.3: IAM Free Resources
- [ ] Create `internal/handlers/aws/iam_role.go`
- [ ] Create `internal/handlers/aws/iam_role_policy.go`
- [ ] Create `internal/handlers/aws/iam_role_policy_attachment.go`
- [ ] Create `internal/handlers/aws/iam_policy.go`
- [ ] Create `internal/handlers/aws/iam_user.go`
- [ ] Create `internal/handlers/aws/iam_user_policy.go`
- [ ] Create `internal/handlers/aws/iam_user_policy_attachment.go`
- [ ] Create `internal/handlers/aws/iam_group.go`
- [ ] Create `internal/handlers/aws/iam_group_policy.go`
- [ ] Create `internal/handlers/aws/iam_group_policy_attachment.go`
- [ ] Create `internal/handlers/aws/iam_group_membership.go`
- [ ] Create `internal/handlers/aws/iam_instance_profile.go`
- [ ] Create `internal/handlers/aws/iam_openid_connect_provider.go`
- [ ] Create `internal/handlers/aws/iam_saml_provider.go`
- [ ] **Cost Calculation:** All return $0 with ConfidenceExact
- [ ] **Write Tests:** Unit tests for each handler
- [ ] **Run All Tests:** Verify all tests pass
- [ ] **Documentation:** Document that these are free resources

#### Task 1.4: Resource Management Free Resources
- [ ] Create `internal/handlers/aws/resourcegroups_group.go`
- [ ] Create `internal/handlers/aws/tags.go` (if applicable)
- [ ] **Cost Calculation:** All return $0 with ConfidenceExact
- [ ] **Write Tests:** Unit tests for each handler
- [ ] **Run All Tests:** Verify all tests pass
- [ ] **Documentation:** Document that these are free resources

#### Task 1.5: Monitoring Free Resources
- [ ] Create `internal/handlers/aws/cloudwatch_dashboard.go`
- [ ] Create `internal/handlers/aws/cloudwatch_log_stream.go`
- [ ] **Cost Calculation:** All return $0 with ConfidenceExact
- [ ] **Write Tests:** Unit tests for each handler
- [ ] **Run All Tests:** Verify all tests pass
- [ ] **Documentation:** Document that these are free resources

#### Task 1.6: Compute Free Resources
- [ ] Create `internal/handlers/aws/launch_configuration.go`
- [ ] Create `internal/handlers/aws/launch_template.go`
- [ ] Create `internal/handlers/aws/autoscaling_group.go`
- [ ] Create `internal/handlers/aws/placement_group.go`
- [ ] **Cost Calculation:** All return $0 with ConfidenceExact (costs come from instances)
- [ ] **Write Tests:** Unit tests for each handler
- [ ] **Run All Tests:** Verify all tests pass
- [ ] **Documentation:** Document that these are free (costs from instances)

**Phase 1 Implementation Notes:**
- All AWS free resources should return $0 with ConfidenceExact
- VPC peering is free but data transfer has costs (note in details)
- IAM resources are all free
- Launch configurations/templates are free (costs from instances)

---

### Phase 2: Azure Free Resources (High Priority)

#### Task 2.1: Networking Free Resources
- [ ] Create `internal/handlers/azure/virtual_network.go`
- [ ] Create `internal/handlers/azure/subnet.go`
- [ ] Create `internal/handlers/azure/network_security_group.go`
- [ ] Create `internal/handlers/azure/network_security_rule.go`
- [ ] Create `internal/handlers/azure/network_interface.go`
- [ ] Create `internal/handlers/azure/route_table.go`
- [ ] Create `internal/handlers/azure/route.go`
- [ ] Create `internal/handlers/azure/network_watcher.go`
- [ ] **Cost Calculation:** All return $0 with ConfidenceExact
- [ ] **Write Tests:** Unit tests for each handler
- [ ] **Run All Tests:** Verify all tests pass
- [ ] **Documentation:** Document that these are free resources

#### Task 2.2: Identity & Access Management Free Resources
- [ ] Create `internal/handlers/azure/role_assignment.go`
- [ ] Create `internal/handlers/azure/role_definition.go`
- [ ] Create `internal/handlers/azure/user_assigned_identity.go`
- [ ] **Cost Calculation:** All return $0 with ConfidenceExact
- [ ] **Write Tests:** Unit tests for each handler
- [ ] **Run All Tests:** Verify all tests pass
- [ ] **Documentation:** Document that these are free resources

#### Task 2.3: Resource Management Free Resources
- [ ] Create `internal/handlers/azure/resource_group.go`
- [ ] Create `internal/handlers/azure/tags.go` (if applicable)
- [ ] Create `internal/handlers/azure/management_lock.go`
- [ ] **Cost Calculation:** All return $0 with ConfidenceExact
- [ ] **Write Tests:** Unit tests for each handler
- [ ] **Run All Tests:** Verify all tests pass
- [ ] **Documentation:** Document that these are free resources

#### Task 2.4: Monitoring Free Resources
- [ ] Create `internal/handlers/azure/monitor_action_group.go`
- [ ] Create `internal/handlers/azure/monitor_metric_alert.go` (basic metrics are free)
- [ ] **Cost Calculation:** All return $0 with ConfidenceExact (basic metrics)
- [ ] **Write Tests:** Unit tests for each handler
- [ ] **Run All Tests:** Verify all tests pass
- [ ] **Documentation:** Document that basic monitoring is free

#### Task 2.5: Compute Free Resources
- [ ] Create `internal/handlers/azure/availability_set.go`
- [ ] Create `internal/handlers/azure/proximity_placement_group.go`
- [ ] **Cost Calculation:** All return $0 with ConfidenceExact
- [ ] **Write Tests:** Unit tests for each handler
- [ ] **Run All Tests:** Verify all tests pass
- [ ] **Documentation:** Document that these are free resources

**Phase 2 Implementation Notes:**
- All Azure free resources should return $0 with ConfidenceExact
- Resource groups are free
- Basic monitoring metrics are free (custom metrics are paid)
- Network watcher has some free features

---

### Phase 3: GCP Free Resources (High Priority)

#### Task 3.1: Networking Free Resources
- [ ] Create `internal/handlers/gcp/compute_network.go`
- [ ] Create `internal/handlers/gcp/compute_subnetwork.go`
- [ ] Create `internal/handlers/gcp/compute_firewall.go`
- [ ] Create `internal/handlers/gcp/compute_route.go`
- [ ] Create `internal/handlers/gcp/compute_router_interface.go`
- [ ] Create `internal/handlers/gcp/compute_router_peer.go`
- [ ] **Cost Calculation:** All return $0 with ConfidenceExact
- [ ] **Write Tests:** Unit tests for each handler
- [ ] **Run All Tests:** Verify all tests pass
- [ ] **Documentation:** Document that these are free resources

#### Task 3.2: Identity & Access Management Free Resources
- [ ] Create `internal/handlers/gcp/project_iam_binding.go`
- [ ] Create `internal/handlers/gcp/project_iam_member.go`
- [ ] Create `internal/handlers/gcp/project_iam_policy.go`
- [ ] Create `internal/handlers/gcp/service_account.go`
- [ ] Create `internal/handlers/gcp/service_account_key.go`
- [ ] Create `internal/handlers/gcp/service_account_iam_binding.go`
- [ ] Create `internal/handlers/gcp/service_account_iam_member.go`
- [ ] Create `internal/handlers/gcp/service_account_iam_policy.go`
- [ ] Create `internal/handlers/gcp/organization_iam_binding.go`
- [ ] Create `internal/handlers/gcp/organization_iam_member.go`
- [ ] Create `internal/handlers/gcp/folder_iam_binding.go`
- [ ] Create `internal/handlers/gcp/folder_iam_member.go`
- [ ] **Cost Calculation:** All return $0 with ConfidenceExact
- [ ] **Write Tests:** Unit tests for each handler
- [ ] **Run All Tests:** Verify all tests pass
- [ ] **Documentation:** Document that these are free resources

#### Task 3.3: Resource Management Free Resources
- [ ] Create `internal/handlers/gcp/project.go`
- [ ] Create `internal/handlers/gcp/folder.go`
- [ ] Create `internal/handlers/gcp/organization.go`
- [ ] Create `internal/handlers/gcp/project_metadata.go`
- [ ] **Cost Calculation:** All return $0 with ConfidenceExact
- [ ] **Write Tests:** Unit tests for each handler
- [ ] **Run All Tests:** Verify all tests pass
- [ ] **Documentation:** Document that these are free resources

#### Task 3.4: Monitoring Free Resources
- [ ] Create `internal/handlers/gcp/monitoring_notification_channel.go`
- [ ] Create `internal/handlers/gcp/monitoring_uptime_check_config.go`
- [ ] **Cost Calculation:** All return $0 with ConfidenceExact
- [ ] **Write Tests:** Unit tests for each handler
- [ ] **Run All Tests:** Verify all tests pass
- [ ] **Documentation:** Document that these are free resources

#### Task 3.5: Compute Free Resources
- [ ] Create `internal/handlers/gcp/compute_health_check.go`
- [ ] Create `internal/handlers/gcp/compute_backend_bucket.go`
- [ ] **Cost Calculation:** All return $0 with ConfidenceExact
- [ ] **Write Tests:** Unit tests for each handler
- [ ] **Run All Tests:** Verify all tests pass
- [ ] **Documentation:** Document that these are free resources

**Phase 3 Implementation Notes:**
- All GCP free resources should return $0 with ConfidenceExact
- IAM bindings are free
- Projects, folders, and organizations are free
- Health checks are free

---

## Implementation Pattern

All free resource handlers should follow this pattern:

```go
package aws

import (
    "context"
    
    "github.com/raafeh/terraquote/internal/handlers"
    "github.com/raafeh/terraquote/internal/pricing/lookup"
)

// VPCHandler handles cost estimation for AWS VPC.
// VPCs are free resources - they incur no cost.
type VPCHandler struct {
    *handlers.BaseHandler
}

// NewVPCHandler creates a new VPC handler.
func NewVPCHandler() *VPCHandler {
    return &VPCHandler{
        BaseHandler: handlers.NewBaseHandler(
            "aws_vpc",
            []string{}, // No usage keys needed for free resources
        ),
    }
}

// EstimateCost returns $0 with ConfidenceExact for VPC (free resource).
func (h *VPCHandler) EstimateCost(ctx context.Context, resourceConfig map[string]interface{}, lookupEngine *lookup.Engine) (*handlers.Estimate, error) {
    return &handlers.Estimate{
        Cost:       0,
        Confidence: handlers.ConfidenceExact,
        Source:     lookup.SourceBundled,
        Details:    "Free resource - no cost",
    }, nil
}
```

## Success Criteria

- [ ] All free resources have handlers implemented
- [ ] All handlers return $0 with ConfidenceExact
- [ ] All unit tests passing (minimum 80% coverage)
- [ ] All handlers registered in `cmd/terraquote/estimate.go` and `cmd/terraquote/check.go`
- [ ] All exported functions/types have godoc comments
- [ ] Free resources no longer appear in UnknownResources list
- [ ] Coverage reporting shows these resources as supported

## Files to Create/Modify

### New Handler Files (60+ files)

**AWS Free Resources:**
- `internal/handlers/aws/vpc.go` and `*_test.go`
- `internal/handlers/aws/subnet.go` and `*_test.go`
- `internal/handlers/aws/internet_gateway.go` and `*_test.go`
- `internal/handlers/aws/route_table.go` and `*_test.go`
- `internal/handlers/aws/route.go` and `*_test.go`
- `internal/handlers/aws/security_group.go` and `*_test.go`
- `internal/handlers/aws/security_group_rule.go` and `*_test.go`
- `internal/handlers/aws/iam_*.go` and `*_test.go` (15+ files)
- And 20+ more free resource handlers...

**Azure Free Resources:**
- `internal/handlers/azure/resource_group.go` and `*_test.go`
- `internal/handlers/azure/virtual_network.go` and `*_test.go`
- `internal/handlers/azure/subnet.go` and `*_test.go`
- `internal/handlers/azure/network_security_group.go` and `*_test.go`
- `internal/handlers/azure/role_assignment.go` and `*_test.go`
- And 15+ more free resource handlers...

**GCP Free Resources:**
- `internal/handlers/gcp/compute_network.go` and `*_test.go`
- `internal/handlers/gcp/compute_subnetwork.go` and `*_test.go`
- `internal/handlers/gcp/compute_firewall.go` and `*_test.go`
- `internal/handlers/gcp/project_iam_*.go` and `*_test.go` (10+ files)
- `internal/handlers/gcp/service_account.go` and `*_test.go`
- And 15+ more free resource handlers...

### Modified Files

- `cmd/terraquote/estimate.go` - Register all free resource handlers
- `cmd/terraquote/check.go` - Register all free resource handlers
- `cmd/terraquote-action/main.go` - Register all free resource handlers

## Related

- [AWS Resource Handlers Plans](../aws/)
- [Azure Resource Handlers Plans](../azure/)
- [GCP Resource Handlers Plans](../gcp/)
- Handler Development Guide: `docs/guides/development/handlers.md`
- Coding Style Guide: `docs/guides/coding-style.md`

---

**Last Updated:** 2025-01-11  
**Status:** Not Started
