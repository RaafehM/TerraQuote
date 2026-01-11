# Handler System

Handlers estimate costs for specific resource types and register with the handler registry.

```mermaid
flowchart LR
  registry[Registry] --> handlerA[AWS Handler]
  registry --> handlerB[Azure Handler]
  registry --> handlerC[GCP Handler]
  handlerA --> calculator[Calculator]
  handlerB --> calculator
  handlerC --> calculator
```

Key files:
- `internal/handlers/interface.go`
- `internal/handlers/registry.go`
- Provider-specific packages under `internal/handlers/{aws,azure,gcp}`.

Development:
- Implement `ResourceHandler` interface.
- Register via `RegisterBatch` or individually.
- Add usage keys and usage cost keys for usage-based modeling.
