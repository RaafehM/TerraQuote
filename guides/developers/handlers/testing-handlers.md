# Testing Handlers

Use table-driven tests and avoid duplicating production logic.

Checklist:
- Cover happy path and error cases.
- Mock pricing lookups; do not call live APIs.
- Validate confidence levels and breakdowns.
- Include usage-based scenarios when applicable.

Example outline:

```go
func TestMyHandler_EstimateCost(t *testing.T) {
  engine := mockLookupEngine(...)
  handler := NewMyHandler()

  tests := []struct {
    name   string
    config map[string]interface{}
    wantErr bool
  }{
    {"basic", map[string]interface{}{"instance_type":"t3.micro", "region":"us-east-1"}, false},
  }

  for _, tt := range tests {
    t.Run(tt.name, func(t *testing.T) {
      got, err := handler.EstimateCost(context.Background(), tt.config, engine)
      if tt.wantErr && err == nil {
        t.Fatalf("expected error")
      }
      if !tt.wantErr && err != nil {
        t.Fatalf("unexpected error: %v", err)
      }
      // assert on got.Cost, got.Confidence, etc.
    })
  }
}
```

