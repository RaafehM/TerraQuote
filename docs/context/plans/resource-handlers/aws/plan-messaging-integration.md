# AWS Resource Handlers Implementation Plan

**Status:** Not Started  
**Priority:** High  
**Epic:** Resource Handler Expansion  
**Location:** `docs/context/plans/resource-handlers/aws/plan-messaging-integration.md`

## Overview

This plan covers implementation of AWS Messaging & Integration handlers for cost estimation. This is part of a larger implementation plan split by resource category.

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

### Phase 8: Messaging & Integration (Medium Priority)

#### Task 8.1: Amazon MQ Broker Handler

- [ ] Create `internal/handlers/aws/mq.go`
- [ ] Extract broker instance type and engine
- [ ] **Cost Calculation:**
  - Extract `broker_name` and `engine_type` (ActiveMQ, RabbitMQ)
  - Extract `host_instance_type`
  - Lookup MQ pricing: service="mq", SKU=instance_type
  - Calculate: instance_price × hours_per_month
- [ ] **Usage Keys:** `broker_instance_type`, `engine_type`, `region`
- [ ] **Write Tests:** Unit tests for MQ
- [ ] **Run All Tests:** Verify all tests pass
- [ ] **Documentation:** Document MQ pricing

#### Task 8.2: MSK Cluster Handler

- [ ] Create `internal/handlers/aws/msk.go`
- [ ] Extract broker instance type, count, and storage
- [ ] **Cost Calculation:**
  - Extract `broker_node_group_info.instance_type` and broker count
  - Extract `broker_node_group_info.ebs_volume_size`
  - Calculate: (broker_instance_price × broker_count) × hours_per_month + (storage_gb × storage_price)
- [ ] **Usage Keys:** `instance_type`, `broker_count`, `region`
- [ ] **Usage Cost Keys:** `storage_gb`
- [ ] **Write Tests:** Unit tests for MSK
- [ ] **Run All Tests:** Verify all tests pass
- [ ] **Documentation:** Document MSK pricing model

#### Task 8.3: AppSync GraphQL API Handler

- [ ] Create `internal/handlers/aws/appsync.go`
- [ ] Extract region
- [ ] **Cost Calculation:**
  - Lookup AppSync pricing: service="appsync", SKU="request"
  - Calculate: requests × price_per_million
  - First 250,000 requests/month are free
- [ ] **Usage Keys:** `region`
- [ ] **Usage Cost Keys:** `requests`
- [ ] **Write Tests:** Unit tests for AppSync
- [ ] **Run All Tests:** Verify all tests pass
- [ ] **Documentation:** Document AppSync pricing

#### Task 8.4: AppSync Resolver Handler

- [ ] Create `internal/handlers/aws/appsync_resolver.go` or extend appsync.go
- [ ] **Cost Calculation:** Costs come from API (requests)
- [ ] **Write Tests:** Unit tests for AppSync resolver
- [ ] **Run All Tests:** Verify all tests pass
- [ ] **Documentation:** Document that resolver has no additional cost

**Phase 8 Implementation Notes:**

- MQ and MSK are instance-based pricing
- AppSync is request-based with free tier
- MSK has storage costs in addition to instance costs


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

- `internal/handlers/aws/appsync.go` and `*_test.go`
- `internal/handlers/aws/appsync_resolver.go` and `*_test.go`
- `internal/handlers/aws/mq.go` and `*_test.go`
- `internal/handlers/aws/msk.go` and `*_test.go`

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
