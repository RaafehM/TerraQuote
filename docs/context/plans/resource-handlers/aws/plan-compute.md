# AWS Resource Handlers Implementation Plan

**Status:** Not Started  
**Priority:** High  
**Epic:** Resource Handler Expansion  
**Location:** `docs/context/plans/resource-handlers/aws/plan-compute.md`

## Overview

This plan covers implementation of AWS Compute Resources handlers for cost estimation. This is part of a larger implementation plan split by resource category.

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

### Phase 1: Compute Resources (High Priority)

#### Task 1.1: EC2 Fleet Handler

- [ ] Create `internal/handlers/aws/ec2_fleet.go`
- [ ] Extract fleet configuration (launch template, target capacity, spot/on-demand mix)
- [ ] Calculate costs for spot vs on-demand instances
- [ ] Handle mixed instance types
- [ ] **Cost Calculation:** 
  - Extract `launch_template_config` for instance types
  - Extract `target_capacity_specification` for capacity
  - Calculate: (spot_price × spot_capacity) + (on_demand_price × on_demand_capacity) × hours_per_month
- [ ] **Write Tests:** Unit tests for fleet cost calculation
- [ ] **Run All Tests:** Verify all tests pass
- [ ] **Documentation:** Document handler and cost calculation approach

#### Task 1.2: Spot Instance Request Handler

- [ ] Create `internal/handlers/aws/spot_instance_request.go`
- [ ] Extract spot instance type and bid price
- [ ] Look up current spot pricing (may require API call or cached data)
- [ ] **Cost Calculation:**
  - Extract `instance_type` and `spot_price`
  - Use spot_price if provided, otherwise lookup current spot price
  - Calculate: spot_price × hours_per_month
- [ ] **Write Tests:** Unit tests with various spot price scenarios
- [ ] **Run All Tests:** Verify all tests pass
- [ ] **Documentation:** Document spot pricing lookup approach

#### Task 1.3: ECS Cluster Handler

- [ ] Create `internal/handlers/aws/ecs_cluster.go`
- [ ] Note: ECS cluster itself is free, but track for coverage
- [ ] **Cost Calculation:** Return $0 with ConfidenceExact
- [ ] **Write Tests:** Unit tests verifying free resource handling
- [ ] **Run All Tests:** Verify all tests pass
- [ ] **Documentation:** Document that ECS cluster is free

#### Task 1.4: ECS Service Handler

- [ ] Create `internal/handlers/aws/ecs_service.go`
- [ ] Extract task definition reference
- [ ] Extract desired count
- [ ] Calculate costs based on Fargate or EC2 launch type
- [ ] **Cost Calculation:**
  - Extract `launch_type` (Fargate vs EC2)
  - For Fargate: Extract `cpu` and `memory` from task definition, calculate: (cpu_price + memory_price) × desired_count × hours_per_month
  - For EC2: Cost comes from underlying EC2 instances (no additional cost)
- [ ] **Write Tests:** Unit tests for Fargate and EC2 launch types
- [ ] **Run All Tests:** Verify all tests pass
- [ ] **Documentation:** Document Fargate vs EC2 cost calculation

#### Task 1.5: ECS Task Definition Handler

- [ ] Create `internal/handlers/aws/ecs_task_definition.go`
- [ ] Extract CPU and memory for Fargate
- [ ] **Cost Calculation:** Similar to ECS Service (Fargate pricing)
- [ ] **Write Tests:** Unit tests for task definition cost calculation
- [ ] **Run All Tests:** Verify all tests pass
- [ ] **Documentation:** Document task definition cost calculation

#### Task 1.6: Fargate Handler (via ECS)

- [ ] Create `internal/handlers/aws/fargate.go` or enhance ECS handlers
- [ ] Extract vCPU and memory allocation
- [ ] **Cost Calculation:**
  - Extract `cpu` and `memory` from task definition or service
  - Lookup Fargate pricing: service="ecs", SKU="Fargate-vCPU" and "Fargate-Memory"
  - Calculate: (vCPU_price × vCPU_count + memory_price × memory_gb) × hours_per_month
- [ ] **Usage Cost Keys:** `vcpu_hours`, `memory_gb_hours`
- [ ] **Write Tests:** Unit tests for Fargate cost calculation
- [ ] **Run All Tests:** Verify all tests pass
- [ ] **Documentation:** Document Fargate pricing model

#### Task 1.7: Batch Compute Environment Handler

- [ ] Create `internal/handlers/aws/batch_compute_environment.go`
- [ ] Extract compute resources (EC2 or Fargate)
- [ ] **Cost Calculation:**
  - Extract `compute_resources.instance_types` or `compute_resources.fargate_configuration`
  - Calculate based on EC2 or Fargate pricing
  - Note: Actual costs depend on job execution (usage-based)
- [ ] **Write Tests:** Unit tests for batch compute environment
- [ ] **Run All Tests:** Verify all tests pass
- [ ] **Documentation:** Document batch cost calculation approach

#### Task 1.8: Batch Job Queue Handler

- [ ] Create `internal/handlers/aws/batch_job_queue.go`
- [ ] Note: Job queue is free, costs come from compute environment
- [ ] **Cost Calculation:** Return $0 with ConfidenceExact
- [ ] **Write Tests:** Unit tests verifying free resource
- [ ] **Run All Tests:** Verify all tests pass
- [ ] **Documentation:** Document that job queue is free

#### Task 1.9: Lightsail Instance Handler

- [ ] Create `internal/handlers/aws/lightsail.go`
- [ ] Extract bundle ID and region
- [ ] **Cost Calculation:**
  - Extract `bundle_id` (e.g., "nano_2_0", "micro_2_0")
  - Lookup Lightsail pricing: service="lightsail", SKU=bundle_id
  - Calculate: bundle_monthly_price
- [ ] **Usage Keys:** `bundle_id`, `region`
- [ ] **Write Tests:** Unit tests for Lightsail cost calculation
- [ ] **Run All Tests:** Verify all tests pass
- [ ] **Documentation:** Document Lightsail pricing model

#### Task 1.10: Lightsail Database Handler

- [ ] Create `internal/handlers/aws/lightsail_database.go` or extend lightsail.go
- [ ] Extract bundle ID and region
- [ ] **Cost Calculation:** Similar to Lightsail instance
- [ ] **Write Tests:** Unit tests for Lightsail database
- [ ] **Run All Tests:** Verify all tests pass
- [ ] **Documentation:** Document Lightsail database pricing

**Phase 1 Implementation Notes:**

- All compute resources should extract region for pricing lookup
- Fargate requires special handling for vCPU + memory pricing
- Spot instances may require dynamic pricing lookup
- ECS/Batch resources that use EC2 inherit EC2 costs (no additional handler needed)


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

- `internal/handlers/aws/batch_compute_environment.go` and `*_test.go`
- `internal/handlers/aws/batch_job_queue.go` and `*_test.go`
- `internal/handlers/aws/ec2_fleet.go` and `*_test.go`
- `internal/handlers/aws/ecs_cluster.go` and `*_test.go`
- `internal/handlers/aws/ecs_service.go` and `*_test.go`
- `internal/handlers/aws/ecs_task_definition.go` and `*_test.go`
- `internal/handlers/aws/fargate.go` and `*_test.go`
- `internal/handlers/aws/lightsail.go` and `*_test.go`
- `internal/handlers/aws/lightsail_database.go` and `*_test.go`
- `internal/handlers/aws/spot_instance_request.go` and `*_test.go`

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
