# Handler Interface

Defined in `internal/handlers/interface.go`:

```go
type ResourceHandler interface {
  ResourceType() string
  EstimateCost(ctx context.Context, resourceConfig map[string]interface{}, lookupEngine *lookup.Engine) (*Estimate, error)
  UsageKeys() []string
  UsageCostKeys() []string
}
```

Guidance:
- `ResourceType` must match Terraform resource type.
- `UsageKeys` drive pricing lookup dimensions.
- `UsageCostKeys` enable usage-based modeling.
- Return meaningful confidence in `Estimate`.
