# AWS Resource Handlers Implementation Plan

**Status:** Not Started  
**Priority:** High  
**Epic:** Resource Handler Expansion  
**Location:** `docs/context/plans/resource-handlers/aws/plan-container-orchestration.md`

## Overview

This plan covers implementation of AWS Container & Orchestration handlers for cost estimation. This is part of a larger implementation plan split by resource category.

## Context

AWS has the largest number of resources to support. Resources are categorized by their primary function to enable parallel development and logical grouping. Each handler must:

- Extract required attributes from Terraform plan JSON
- Look up pricing from the pricing engine
- Calculate monthly costs (fixed + usage-based)
- Return estimates with appropriate confidence levels
- Support usage-based cost modeling where applicable

## Dependencies

- **Requires:** Core estimation framework (US-1.1), Pricing data sync (US-5.1), Usage-based cost modeling (US-1.4)
- **Blocks:** None (can be developed incrementally)
- **Can parallel with:** Azure and GCP handler implementations

## Cost Calculation Approaches

### Fixed Cost Resources

- **Instance-based:** EC2, RDS, ElastiCache - Calculate: (instance_price × hours_per_month)
- **Storage-based:** EBS, S3, EFS - Calculate: (storage_gb × price_per_gb_month)
- **Service-based:** EKS cluster, NAT Gateway - Calculate: (service_hourly_rate × hours_per_month)

### Usage-Based Resources

- **Request-based:** Lambda, API Gateway, SQS - Requires usage profile with request counts
- **Data transfer:** CloudFront, NAT Gateway - Requires usage profile with data transfer GB
- **Storage operations:** S3, EFS - Requires usage profile with operation counts

### Hybrid Resources

- **Load Balancers:** Fixed hourly cost + LCU/data transfer usage costs
- **Databases:** Instance cost + storage cost + backup cost (if applicable)


## Implementation Phase

### Phase 7: Container & Orchestration (Medium Priority)

#### Task 7.1: EKS Fargate Profile Handler

- [ ] Create `internal/handlers/aws/eks_fargate.go` or extend eks.go
- [ ] Extract vCPU and memory allocation
- [ ] **Cost Calculation:**
  - Extract `selector` to identify pods using Fargate
  - Calculate Fargate costs: (vCPU_price × vCPU_count + memory_price × memory_gb) × hours_per_month
  - Note: Requires pod configuration to determine actual usage
- [ ] **Usage Keys:** `region`
- [ ] **Usage Cost Keys:** `vcpu_hours`, `memory_gb_hours`
- [ ] **Write Tests:** Unit tests for EKS Fargate
- [ ] **Run All Tests:** Verify all tests pass
- [ ] **Documentation:** Document EKS Fargate pricing

#### Task 7.2: ECR Repository Handler

- [ ] Create `internal/handlers/aws/ecr.go`
- [ ] Extract region
- [ ] **Cost Calculation:**
  - Lookup ECR pricing: service="ecr", SKU="storage"
  - Calculate: storage_gb × price_per_gb_month
  - Data transfer costs are usage-based
- [ ] **Usage Keys:** `region`
- [ ] **Usage Cost Keys:** `storage_gb`, `data_transfer_gb`
- [ ] **Write Tests:** Unit tests for ECR
- [ ] **Run All Tests:** Verify all tests pass
- [ ] **Documentation:** Document ECR pricing

#### Task 7.3: ECR Lifecycle Policy Handler

- [ ] Create `internal/handlers/aws/ecr_lifecycle.go` or extend ecr.go
- [ ] **Cost Calculation:** No direct cost (affects storage costs)
- [ ] **Write Tests:** Unit tests for lifecycle policy
- [ ] **Run All Tests:** Verify all tests pass
- [ ] **Documentation:** Document that lifecycle policy reduces storage costs

**Phase 7 Implementation Notes:**

- EKS Fargate requires pod configuration to estimate accurately
- ECR costs are storage + data transfer
- Lifecycle policies affect storage costs but don't have direct costs


## Success Criteria

- [ ] All tasks in this phase completed with handlers implemented
- [ ] All unit tests passing (minimum 80% coverage)
- [ ] All handlers registered in `cmd/terraquote/estimate.go` and `cmd/terraquote/check.go`
- [ ] All exported functions/types have godoc comments
- [ ] Documentation updated (code, plans, guides)
- [ ] Cost calculation approaches documented for each resource type
- [ ] Usage cost keys properly defined for usage-based resources
## Files to Create/Modify

### New Handler Files

- `internal/handlers/aws/ecr.go` and `*_test.go`
- `internal/handlers/aws/ecr_lifecycle.go` and `*_test.go`
- `internal/handlers/aws/eks_fargate.go` and `*_test.go`

### Modified Files

- `cmd/terraquote/estimate.go` - Register new handlers
- `cmd/terraquote/check.go` - Register new handlers
- `cmd/terraquote-action/main.go` - Register new handlers

## Related

- Other AWS Resource Handler Plans: See `docs/context/plans/resource-handlers/aws/` for other categories
- [Free Resources Handler Plan](../common/plan-free-resources-handlers.md)
- Handler Development Guide: `docs/guides/development/handlers.md`
- Coding Style Guide: `docs/guides/coding-style.md`

---

**Last Updated:** 2025-01-11  
**Status:** Not Started
