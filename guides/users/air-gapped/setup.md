# Setup (Air-Gapped)

## Online Environment (Source)

- Go 1.21+ and Terraform installed.
- Access to cloud provider pricing APIs.
- Terraquote built locally: `go build -o bin/terraquote ./cmd/terraquote`.
- Storage location with enough space for cache export.

## Air-Gapped Environment (Target)

- Same terraquote binary version.
- SQLite available (bundled by terraquote).
- Transfer mechanism approved by security (USB, artifact mirror).

## Files to Transfer

- Exported cache archive (e.g., `pricing-cache.tar.gz`).
- Metadata file (`pricing-cache.tar.gz.metadata.json`).
- Optional: custom pricing overrides and usage profiles.

## Network Notes

- No outbound requests are made when `--offline` is used or when cache exists.
- Ensure file permissions allow terraquote to read/write cache locations.

