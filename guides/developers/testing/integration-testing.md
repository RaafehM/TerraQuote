# Integration Testing

Use integration tests for end-to-end estimation flows.

Guidelines:
- Use fixtures under `test/fixtures`.
- Mark tests with build tag `integration` when network or real credentials are required.

Run:

```bash
go test -tags=integration ./test/integration/...
```

