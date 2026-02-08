# Unit Testing

## Where unit tests live

Unit tests for `internal/*` packages live under **`test/unit/internal/`** with the build tag `unit`. They use black-box testing (`package *_test`) so the package is imported as an external dependency. This keeps a single test strategy and avoids duplicating tests.

- **Do not** add in-package `*_test.go` files for packages under `internal/` (e.g. `internal/usage`, `internal/pricing`). Add new unit tests under `test/unit/internal/` instead.
- Tests in `cmd/` and other non-`internal` code may keep in-package tests next to the code.
- CI and `make test` run unit tests with `-tags=unit` so the `test/unit/` suite is included.

Run unit tests (including `test/unit/`):

```bash
go test -tags=unit ./...
```

Or run everything (unit + integration):

```bash
make test
# or: go test -tags=unit,integration ./...
```

## Principles

- Test behavior, not implementation details.
- Table-driven tests for coverage.
- Mock external dependencies (pricing lookup, file IO).

