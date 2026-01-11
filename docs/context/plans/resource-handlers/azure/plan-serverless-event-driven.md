# Azure Resource Handlers Implementation Plan

**Status:** Not Started  
**Priority:** High  
**Epic:** Resource Handler Expansion  
**Location:** `docs/context/plans/resource-handlers/azure/plan-serverless-event-driven.md`

## Overview

This plan covers implementation of AZURE Serverless & Event-Driven handlers for cost estimation. This is part of a larger implementation plan split by resource category.

## Context

Azure resources are managed through the Azure Resource Manager (ARM) API. Azure pricing is typically structured around:
- Service tiers (Basic, Standard, Premium)
- vCore/DTU-based pricing for databases
- Consumption-based pricing for serverless services
- Pay-per-GB for storage
- Pay-per-operation for many services

Each handler must:
- Extract required attributes from Terraform plan JSON
- Look up pricing from the pricing engine (Azure Retail Prices API - public, no credentials needed)
- Calculate monthly costs (fixed + usage-based)
- Return estimates with appropriate confidence levels
- Support usage-based cost modeling where applicable

## Dependencies

- **Requires:** Core estimation framework (US-1.1), Pricing data sync (US-5.1), Usage-based cost modeling (US-1.4)
- **Blocks:** None (can be developed incrementally)
- **Can parallel with:** AWS and GCP handler implementations

## Cost Calculation Approaches

### Fixed Cost Resources
- **VM-based:** Virtual Machines, VM Scale Sets - Calculate: (vm_size_price × hours_per_month)
- **Storage-based:** Storage Accounts, Managed Disks - Calculate: (storage_gb × price_per_gb_month)
- **Service-tier-based:** App Service Plans, SQL Databases - Calculate: (tier_monthly_price)

### Usage-Based Resources
- **Request-based:** Functions, Logic Apps, Event Grid - Requires usage profile with request/execution counts
- **Data transfer:** CDN, Load Balancers - Requires usage profile with data transfer GB
- **Storage operations:** Storage Accounts - Requires usage profile with operation counts

### Hybrid Resources
- **Databases:** Instance cost (DTU/vCore) + storage cost + backup cost
- **Container Services:** Base service cost + compute costs from underlying VMs


## Implementation Phase

### Phase 5: Serverless & Event-Driven (Medium Priority)

#### Task 5.1: Function App Handler
- [ ] Create `internal/handlers/azure/function_app.go`
- [ ] Extract App Service Plan reference and location
- [ ] **Cost Calculation:**
  - Extract `app_service_plan_id` to determine plan type
  - Consumption Plan: Pay-per-execution
  - App Service Plan: Cost from plan
  - Calculate based on plan type
- [ ] **Usage Keys:** `location`, `app_service_plan_id`
- [ ] **Usage Cost Keys:** `executions`, `execution_time_ms` (for Consumption Plan)
- [ ] **Write Tests:** Unit tests for Function App
- [ ] **Run All Tests:** Verify all tests pass
- [ ] **Documentation:** Document Function App pricing (Consumption vs App Service Plan)

#### Task 5.2: Logic App Workflow Handler
- [ ] Create `internal/handlers/azure/logic_app.go`
- [ ] Extract location and workflow type
- [ ] **Cost Calculation:**
  - Extract `sku.name` (Consumption, Standard, Basic, etc.)
  - Extract `location`
  - Consumption: Pay-per-action execution
  - Standard: Fixed monthly price
  - Calculate based on workflow type
- [ ] **Usage Keys:** `location`, `sku_name`
- [ ] **Usage Cost Keys:** `actions` (for Consumption)
- [ ] **Write Tests:** Unit tests for Logic App
- [ ] **Run All Tests:** Verify all tests pass
- [ ] **Documentation:** Document Logic App pricing model

#### Task 5.3: Event Grid Topic Handler
- [ ] Create `internal/handlers/azure/eventgrid.go`
- [ ] Extract location
- [ ] **Cost Calculation:**
  - Lookup Event Grid pricing: service="Event Grid", SKU="Topic"
  - Calculate: events × price_per_million
  - First 100K operations/month are free
- [ ] **Usage Keys:** `location`
- [ ] **Usage Cost Keys:** `events`
- [ ] **Write Tests:** Unit tests for Event Grid Topic
- [ ] **Run All Tests:** Verify all tests pass
- [ ] **Documentation:** Document Event Grid pricing

#### Task 5.4: Event Grid Event Subscription Handler
- [ ] Create `internal/handlers/azure/eventgrid_subscription.go` or extend eventgrid.go
- [ ] **Cost Calculation:** Costs come from topic (events)
- [ ] **Usage Cost Keys:** `events`
- [ ] **Write Tests:** Unit tests for Event Grid Subscription
- [ ] **Run All Tests:** Verify all tests pass
- [ ] **Documentation:** Document that subscription has no additional cost

#### Task 5.5: Event Hub Namespace Handler
- [ ] Create `internal/handlers/azure/eventhub_namespace.go` or extend eventhub.go
- [ ] Extract SKU and location
- [ ] **Cost Calculation:**
  - Extract `sku` (Basic, Standard)
  - Extract `capacity` (throughput units for Standard)
  - Extract `location`
  - Basic: Pay-per-throughput-unit
  - Standard: Pay-per-throughput-unit + ingress/egress
  - Calculate: (throughput_units × tu_price × hours_per_month) + (ingress_gb × ingress_price) + (egress_gb × egress_price)
- [ ] **Usage Keys:** `sku`, `location`
- [ ] **Usage Cost Keys:** `throughput_units`, `ingress_gb`, `egress_gb`
- [ ] **Write Tests:** Unit tests for Event Hub Namespace
- [ ] **Run All Tests:** Verify all tests pass
- [ ] **Documentation:** Document Event Hub Namespace pricing

#### Task 5.6: Event Hub Handler
- [ ] Create `internal/handlers/azure/eventhub.go`
- [ ] Extract namespace reference and partition count
- [ ] **Cost Calculation:**
  - Extract `partition_count`
  - Costs come from namespace (throughput units + data transfer)
- [ ] **Usage Keys:** `namespace_name`, `location`
- [ ] **Usage Cost Keys:** `throughput_units`, `ingress_gb`, `egress_gb`
- [ ] **Write Tests:** Unit tests for Event Hub
- [ ] **Run All Tests:** Verify all tests pass
- [ ] **Documentation:** Document Event Hub pricing

#### Task 5.7: Service Bus Namespace Handler
- [ ] Create `internal/handlers/azure/servicebus_namespace.go` or extend servicebus.go
- [ ] Extract SKU and location
- [ ] **Cost Calculation:**
  - Extract `sku` (Basic, Standard, Premium)
  - Extract `location`
  - Basic: $0.05 per million operations
  - Standard: $0.05 per million operations + messaging units
  - Premium: Fixed monthly price per messaging unit
  - Calculate based on SKU
- [ ] **Usage Keys:** `sku`, `location`
- [ ] **Usage Cost Keys:** `operations`, `messaging_units` (for Premium)
- [ ] **Write Tests:** Unit tests for Service Bus Namespace
- [ ] **Run All Tests:** Verify all tests pass
- [ ] **Documentation:** Document Service Bus Namespace pricing

#### Task 5.8: Service Bus Queue Handler
- [ ] Create `internal/handlers/azure/servicebus_queue.go` or extend servicebus.go
- [ ] Extract namespace reference
- [ ] **Cost Calculation:**
  - Costs come from namespace (operations)
- [ ] **Usage Keys:** `namespace_name`, `location`
- [ ] **Usage Cost Keys:** `operations`
- [ ] **Write Tests:** Unit tests for Service Bus Queue
- [ ] **Run All Tests:** Verify all tests pass
- [ ] **Documentation:** Document Service Bus Queue pricing

#### Task 5.9: Service Bus Topic Handler
- [ ] Create `internal/handlers/azure/servicebus_topic.go` or extend servicebus.go
- [ ] Extract namespace reference
- [ ] **Cost Calculation:**
  - Costs come from namespace (operations)
- [ ] **Usage Keys:** `namespace_name`, `location`
- [ ] **Usage Cost Keys:** `operations`
- [ ] **Write Tests:** Unit tests for Service Bus Topic
- [ ] **Run All Tests:** Verify all tests pass
- [ ] **Documentation:** Document Service Bus Topic pricing

#### Task 5.10: Service Bus Subscription Handler
- [ ] Create `internal/handlers/azure/servicebus_subscription.go` or extend servicebus.go
- [ ] Extract topic reference
- [ ] **Cost Calculation:**
  - Costs come from namespace via topic (operations)
- [ ] **Usage Cost Keys:** `operations`
- [ ] **Write Tests:** Unit tests for Service Bus Subscription
- [ ] **Run All Tests:** Verify all tests pass
- [ ] **Documentation:** Document that subscription has no additional cost

**Phase 5 Implementation Notes:**
- Function Apps can use Consumption Plan (pay-per-execution) or App Service Plan (fixed cost)
- Logic Apps have Consumption (pay-per-action) and Standard (fixed) pricing
- Event Hub and Service Bus have namespace-level pricing
- Most serverless services have free tiers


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

- `internal/handlers/azure/eventgrid.go` and `*_test.go`
- `internal/handlers/azure/eventgrid_subscription.go` and `*_test.go`
- `internal/handlers/azure/eventhub.go` and `*_test.go`
- `internal/handlers/azure/eventhub_namespace.go` and `*_test.go`
- `internal/handlers/azure/function_app.go` and `*_test.go`
- `internal/handlers/azure/logic_app.go` and `*_test.go`
- `internal/handlers/azure/servicebus_namespace.go` and `*_test.go`
- `internal/handlers/azure/servicebus_queue.go` and `*_test.go`
- `internal/handlers/azure/servicebus_subscription.go` and `*_test.go`
- `internal/handlers/azure/servicebus_topic.go` and `*_test.go`

### Modified Files

- `cmd/terraquote/estimate.go` - Register new handlers
- `cmd/terraquote/check.go` - Register new handlers
- `cmd/terraquote-action/main.go` - Register new handlers

## Related

- Other AZURE Resource Handler Plans: See `docs/context/plans/resource-handlers/azure/` for other categories
- [Free Resources Handler Plan](../common/plan-free-resources-handlers.md)
- Handler Development Guide: `docs/guides/development/handlers.md`
- Coding Style Guide: `docs/guides/coding-style.md`

---

**Last Updated:** 2025-01-11  
**Status:** Not Started
