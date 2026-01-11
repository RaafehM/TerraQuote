# Pricing Engine

Core concepts:
- SQLite cache as primary pricing source.
- Optional API fallback when online.
- Custom pricing file overrides.
- Offline detection to avoid outbound calls.

Flow:

```mermaid
flowchart LR
  handler[Handler] --> lookup[Lookup Engine]
  lookup --> cache[Cache]
  lookup --> custom[Custom Pricing]
  lookup --> ondemand[On-Demand APIs]
  lookup --> result[Price Result]
```

Files of interest:
- `internal/pricing/cache` — DB setup and queries.
- `internal/pricing/lookup` — engine orchestration.
- `internal/pricing/offline` — detection and exporters/importers.
- `internal/pricing/custom` — override parsing and CUR/billing importers.
