# Estimation Flow

End-to-end sequence from input to output.

```mermaid
sequenceDiagram
  participant CLI
  participant Parser
  participant Registry
  participant Handlers
  participant Lookup
  participant Calculator
  participant Thresholds
  participant Formatter

  CLI->>Parser: parse plan.json or HCL
  Parser->>Registry: build resource changes
  Registry->>Handlers: dispatch by resource type
  Handlers->>Lookup: request pricing (cache/API/custom)
  Lookup-->>Handlers: price results
  Handlers->>Calculator: resource estimates
  Calculator->>Thresholds: evaluate limits
  Calculator->>Formatter: aggregate results
  Thresholds-->>CLI: exit code (fail/warn/ok)
  Formatter-->>CLI: output (table/json/CI)
```

Exit codes:
- `0` success under thresholds.
- `1` threshold exceeded with fail action.
- `2` estimation error.
