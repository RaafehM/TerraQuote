# Environment Setup

```bash
git clone https://github.com/raafeh/terraquote.git
cd terraquote
go mod download
go build -o bin/terraquote ./cmd/terraquote
```

Optional: install dev tools

```bash
make install-tools
```

Run tests:

```bash
go test ./...
```

