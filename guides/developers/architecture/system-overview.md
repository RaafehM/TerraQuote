# System Overview

terraquote consumes Terraform plans or HCL, looks up pricing, and outputs cost estimates with confidence levels and platform-specific formatting.

```mermaid
flowchart TD
  user[User/CI] --> cli[CLI Commands]
  cli --> parser[Parser (plan/HCL)]
  parser --> registry[Handler Registry]
  registry --> handlers[Resource Handlers]
  handlers --> lookup[Pricing Lookup Engine]
  lookup --> cache[SQLite Pricing Cache]
  lookup --> apis[Provider APIs]
  handlers --> calculator[Cost Calculator]
  calculator --> formatter[Output Formatters]
  formatter --> output[Table/JSON/CI Formats]
```

Key packages:
- `internal/parser` — plan/HCL parsing and variable resolution.
- `internal/handlers` — resource-specific cost estimators and registry.
- `internal/pricing` — cache, sync, offline, and custom pricing.
- `internal/estimate` — calculator and thresholds.
- `internal/output` — formatters for console and CI platforms.
