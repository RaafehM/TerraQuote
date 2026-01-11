# AWS Resource Handlers Implementation Plan

**Status:** Not Started  
**Priority:** High  
**Epic:** Resource Handler Expansion  
**Location:** `docs/context/plans/resource-handlers/aws/plan-monitoring-logging.md`

## Overview

This plan covers implementation of AWS Monitoring & Logging handlers for cost estimation. This is part of a larger implementation plan split by resource category.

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

### Phase 9: Monitoring & Logging (Lower Priority)

#### Task 9.1: CloudWatch Log Group Handler

- [ ] Create `internal/handlers/aws/cloudwatch_logs.go`
- [ ] Extract region
- [ ] **Cost Calculation:**
  - Lookup CloudWatch Logs pricing: service="logs", SKU="ingestion" and "storage"
  - Calculate: (ingestion_gb × ingestion_price) + (storage_gb × storage_price)
  - First 5 GB ingestion/month is free
- [ ] **Usage Keys:** `region`
- [ ] **Usage Cost Keys:** `ingestion_gb`, `storage_gb`
- [ ] **Write Tests:** Unit tests for CloudWatch Logs
- [ ] **Run All Tests:** Verify all tests pass
- [ ] **Documentation:** Document CloudWatch Logs pricing

#### Task 9.2: CloudWatch Metric Alarm Handler

- [ ] Create `internal/handlers/aws/cloudwatch_alarm.go`
- [ ] Extract region and metric type
- [ ] **Cost Calculation:**
  - Basic metrics: Free
  - Custom metrics: $0.30 per metric per month
  - High-resolution metrics: $0.30 per metric per month
  - Calculate: custom_metrics × price_per_metric
- [ ] **Usage Keys:** `region`
- [ ] **Usage Cost Keys:** `custom_metrics`, `alarm_evaluations`
- [ ] **Write Tests:** Unit tests for CloudWatch alarms
- [ ] **Run All Tests:** Verify all tests pass
- [ ] **Documentation:** Document CloudWatch alarm pricing

#### Task 9.3: CloudWatch Insight Rule Handler

- [ ] Create `internal/handlers/aws/cloudwatch_insights.go`
- [ ] Extract region
- [ ] **Cost Calculation:**
  - Lookup CloudWatch Insights pricing: service="cloudwatch", SKU="insight-rule"
  - Calculate: rule_evaluations × price_per_evaluation
- [ ] **Usage Keys:** `region`
- [ ] **Usage Cost Keys:** `rule_evaluations`
- [ ] **Write Tests:** Unit tests for CloudWatch Insights
- [ ] **Run All Tests:** Verify all tests pass
- [ ] **Documentation:** Document CloudWatch Insights pricing

**Phase 9 Implementation Notes:**

- CloudWatch Logs has ingestion + storage costs
- CloudWatch alarms are free for basic metrics, paid for custom metrics
- Most monitoring resources have free tiers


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

- `internal/handlers/aws/cloudwatch_alarm.go` and `*_test.go`
- `internal/handlers/aws/cloudwatch_insights.go` and `*_test.go`
- `internal/handlers/aws/cloudwatch_logs.go` and `*_test.go`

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
