# Data Flow

```mermaid
flowchart LR
  plan[plan.json or HCL] --> parser[Parser]
  parser --> changes[Resource Changes]
  changes --> registry[Handler Registry]
  registry --> handlers[Handlers]
  handlers --> lookup[Lookup Engine]
  lookup --> cache[Cache (SQLite)]
  lookup --> providers[Cloud Pricing APIs]
  handlers --> calculator[Calculator]
  calculator --> thresholds[Threshold Evaluator]
  thresholds --> formatter[Output Formatter]
  calculator --> formatter
```

Notes:
- Lookup engine uses cache first, then provider APIs if online.
- Threshold evaluator can fail or warn based on configuration.
- Formatters include platform-specific outputs (GitHub, GitLab, Azure DevOps, Bitbucket, Jenkins).
