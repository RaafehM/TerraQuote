# Artifact Storage

Store and retrieve pricing cache through supported backends: local, S3, and GitHub Releases.

## Local

```bash
./bin/terraquote pricing download --storage-type local --storage-config ./artifacts
./bin/terraquote pricing upload --storage-type local --storage-config ./artifacts
```

## S3

`s3-config.json`:

```json
{
  "bucket": "my-pricing-cache",
  "region": "us-east-1",
  "prefix": "terraquote/"
}
```

Commands:

```bash
./bin/terraquote pricing download --storage-type s3 --storage-config s3-config.json --version v2025-01-15
./bin/terraquote pricing upload --storage-type s3 --storage-config s3-config.json --version v2025-01-15
```

## GitHub Releases

`github-config.json`:

```json
{
  "owner": "your-org",
  "repo": "terraquote-cache",
  "token": "ghp_xxx"
}
```

Commands:

```bash
./bin/terraquote pricing download --storage-type github --storage-config github-config.json --version v2025-01-15
./bin/terraquote pricing upload --storage-type github --storage-config github-config.json --version v2025-01-15
```

## Tips

- Keep versions date-stamped for traceability.
- Store config files securely; avoid committing secrets.
- Prefer download/upload in CI to avoid long sync times.

