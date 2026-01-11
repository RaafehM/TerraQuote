# AWS Resource Handlers Implementation Plan

**Status:** Not Started  
**Priority:** High  
**Epic:** Resource Handler Expansion  
**Location:** `docs/context/plans/resource-handlers/aws/plan-serverless-event-driven.md`

## Overview

This plan covers implementation of AWS Serverless & Event-Driven handlers for cost estimation. This is part of a larger implementation plan split by resource category.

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

### Phase 5: Serverless & Event-Driven (Medium Priority)

#### Task 5.1: Lambda Layer Handler

- [ ] Create `internal/handlers/aws/lambda_layer.go`
- [ ] Extract layer size and region
- [ ] **Cost Calculation:**
  - Extract layer size from `compatible_runtimes` or storage
  - Lookup Lambda storage pricing: service="lambda", SKU="layer-storage"
  - Calculate: layer_size_gb × price_per_gb_month
- [ ] **Usage Keys:** `region`
- [ ] **Usage Cost Keys:** `storage_gb`
- [ ] **Write Tests:** Unit tests for Lambda layer
- [ ] **Run All Tests:** Verify all tests pass
- [ ] **Documentation:** Document Lambda layer pricing

#### Task 5.2: Step Functions State Machine Handler

- [ ] Create `internal/handlers/aws/stepfunctions.go`
- [ ] Extract region
- [ ] **Cost Calculation:**
  - Lookup Step Functions pricing: service="stepfunctions", SKU="state-transition"
  - Calculate: state_transitions × price_per_transition
  - First 4,000 transitions/month are free
- [ ] **Usage Keys:** `region`
- [ ] **Usage Cost Keys:** `state_transitions`
- [ ] **Write Tests:** Unit tests for Step Functions
- [ ] **Run All Tests:** Verify all tests pass
- [ ] **Documentation:** Document Step Functions pricing

#### Task 5.3: EventBridge Rule Handler

- [ ] Create `internal/handlers/aws/eventbridge.go`
- [ ] Extract event bus type and region
- [ ] **Cost Calculation:**
  - Extract `event_bus_name` (default vs custom)
  - Default bus: Free for AWS events, $1.00 per million custom events
  - Custom bus: $1.00 per million events
  - Calculate: custom_events × price_per_million
- [ ] **Usage Keys:** `region`, `event_bus_name`
- [ ] **Usage Cost Keys:** `custom_events`
- [ ] **Write Tests:** Unit tests for EventBridge
- [ ] **Run All Tests:** Verify all tests pass
- [ ] **Documentation:** Document EventBridge pricing

#### Task 5.4: SNS Topic Handler

- [ ] Create `internal/handlers/aws/sns.go`
- [ ] Extract region
- [ ] **Cost Calculation:**
  - Lookup SNS pricing: service="sns", SKU="request"
  - Calculate: messages × price_per_message
  - First 1M requests/month are free
- [ ] **Usage Keys:** `region`
- [ ] **Usage Cost Keys:** `messages`
- [ ] **Write Tests:** Unit tests for SNS
- [ ] **Run All Tests:** Verify all tests pass
- [ ] **Documentation:** Document SNS pricing

#### Task 5.5: SNS Subscription Handler

- [ ] Create `internal/handlers/aws/sns_subscription.go` or extend sns.go
- [ ] **Cost Calculation:** Costs come from topic (messages)
- [ ] **Usage Cost Keys:** `messages`
- [ ] **Write Tests:** Unit tests for SNS subscription
- [ ] **Run All Tests:** Verify all tests pass
- [ ] **Documentation:** Document SNS subscription (no additional cost)

#### Task 5.6: SQS Queue Handler

- [ ] Create `internal/handlers/aws/sqs.go`
- [ ] Extract queue type (standard vs FIFO) and region
- [ ] **Cost Calculation:**
  - Extract `fifo_queue` boolean
  - Standard queue: $0.40 per million requests
  - FIFO queue: $0.50 per million requests
  - Calculate: requests × price_per_million
- [ ] **Usage Keys:** `region`, `fifo_queue`
- [ ] **Usage Cost Keys:** `requests`
- [ ] **Write Tests:** Unit tests for SQS
- [ ] **Run All Tests:** Verify all tests pass
- [ ] **Documentation:** Document SQS pricing

#### Task 5.7: Kinesis Stream Handler

- [ ] Create `internal/handlers/aws/kinesis.go`
- [ ] Extract shard count and region
- [ ] **Cost Calculation:**
  - Extract `shard_count`
  - Lookup Kinesis pricing: service="kinesis", SKU="shard-hour"
  - Calculate: (shard_count × shard_hourly_price × hours_per_month) + (data_ingested_gb × ingestion_price) + (data_retrieval_gb × retrieval_price)
- [ ] **Usage Keys:** `region`, `shard_count`
- [ ] **Usage Cost Keys:** `data_ingested_gb`, `data_retrieval_gb`
- [ ] **Write Tests:** Unit tests for Kinesis
- [ ] **Run All Tests:** Verify all tests pass
- [ ] **Documentation:** Document Kinesis pricing model

#### Task 5.8: Kinesis Firehose Handler

- [ ] Create `internal/handlers/aws/kinesis_firehose.go`
- [ ] Extract region
- [ ] **Cost Calculation:**
  - Lookup Firehose pricing: service="firehose", SKU="ingestion"
  - Calculate: data_ingested_gb × price_per_gb
- [ ] **Usage Keys:** `region`
- [ ] **Usage Cost Keys:** `data_ingested_gb`
- [ ] **Write Tests:** Unit tests for Firehose
- [ ] **Run All Tests:** Verify all tests pass
- [ ] **Documentation:** Document Firehose pricing

#### Task 5.9: Kinesis Analytics Handler

- [ ] Create `internal/handlers/aws/kinesis_analytics.go`
- [ ] Extract KPU count and region
- [ ] **Cost Calculation:**
  - Extract KPU (Kinesis Processing Units) from application configuration
  - Lookup Kinesis Analytics pricing: service="kinesisanalytics", SKU="kpu-hour"
  - Calculate: kpu_count × kpu_hourly_price × hours_per_month
- [ ] **Usage Keys:** `region`
- [ ] **Usage Cost Keys:** `kpu_hours`
- [ ] **Write Tests:** Unit tests for Kinesis Analytics
- [ ] **Run All Tests:** Verify all tests pass
- [ ] **Documentation:** Document Kinesis Analytics pricing

#### Task 5.10: EventBridge Event Bus Handler

- [ ] Create `internal/handlers/aws/eventbridge_bus.go` or extend eventbridge.go
- [ ] Extract bus name (default vs custom)
- [ ] **Cost Calculation:** Similar to EventBridge rule
- [ ] **Write Tests:** Unit tests for event bus
- [ ] **Run All Tests:** Verify all tests pass
- [ ] **Documentation:** Document event bus pricing

**Phase 5 Implementation Notes:**

- All serverless resources are primarily usage-based
- Most have free tiers (first N requests/messages free)
- SQS has different pricing for standard vs FIFO
- Kinesis has complex pricing (shards + data ingestion + retrieval)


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

- `internal/handlers/aws/eventbridge.go` and `*_test.go`
- `internal/handlers/aws/eventbridge_bus.go` and `*_test.go`
- `internal/handlers/aws/kinesis.go` and `*_test.go`
- `internal/handlers/aws/kinesis_analytics.go` and `*_test.go`
- `internal/handlers/aws/kinesis_firehose.go` and `*_test.go`
- `internal/handlers/aws/lambda_layer.go` and `*_test.go`
- `internal/handlers/aws/sns.go` and `*_test.go`
- `internal/handlers/aws/sns_subscription.go` and `*_test.go`
- `internal/handlers/aws/sqs.go` and `*_test.go`
- `internal/handlers/aws/stepfunctions.go` and `*_test.go`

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
