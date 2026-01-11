# Creating Handlers

Steps:
1. Implement `ResourceHandler` (see `internal/handlers/interface.go`).
2. Register in `cmd/terraquote` via registry batch.
3. Add tests (table-driven).
4. Document exported types.

Template:

```go
type MyHandler struct {
  *handlers.BaseHandler
}

func NewMyHandler() *MyHandler {
  return &MyHandler{
    BaseHandler: handlers.NewBaseHandlerWithUsageCostKeys(
      "aws_my_resource",
      []string{"instance_type", "region"},
      []string{"requests", "storage_gb"},
    ),
  }
}

func (h *MyHandler) EstimateCost(ctx context.Context, cfg map[string]interface{}, engine *lookup.Engine) (*handlers.Estimate, error) {
  // 1) Extract attributes
  // 2) Build lookup keys
  // 3) Query engine
  // 4) Return Estimate with confidence
  return nil, nil
}
```

Registration example:

```go
registry := handlers.NewRegistry()
_ = registry.RegisterBatch([]handlers.ResourceHandler{
  NewMyHandler(),
  // ...
})
```
