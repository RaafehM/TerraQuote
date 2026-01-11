# Component Diagrams

```mermaid
flowchart TD
  subgraph cli[CLI Layer]
    estimateCmd[estimate]
    checkCmd[check]
    pricingCmd[pricing]
  end

  subgraph core[Core]
    parser[Parser]
    registry[Handler Registry]
    calculator[Calculator]
    thresholds[Threshold Evaluator]
  end

  subgraph pricing[Pricing]
    cache[SQLite Cache]
    sync[Sync/Export/Import]
    custom[Custom Pricing]
    offline[Offline Detection]
  end

  subgraph output[Output]
    table[Table Formatter]
    json[JSON Formatter]
    ci[CI Formatters]
  end

  cli --> parser
  parser --> registry
  registry --> calculator
  calculator --> thresholds
  calculator --> output
  thresholds --> output
  calculator --> pricing
  pricing --> cache
  pricing --> custom
  pricing --> offline
  pricing --> sync
```

