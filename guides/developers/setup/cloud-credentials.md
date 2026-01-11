# Cloud Credentials

## AWS

- Uses default credential chain (env vars, shared config, IAM role).
- For sync: `AWS_ACCESS_KEY_ID`, `AWS_SECRET_ACCESS_KEY`, optional `AWS_PROFILE`.

## Azure

- Public retail prices API works without auth; credentials optional.
- Future authenticated flows can use `AZURE_TENANT_ID`, `AZURE_CLIENT_ID`, `AZURE_CLIENT_SECRET`.

## GCP

- Set `GCP_PROJECT_ID` for pricing sync.
- Use Application Default Credentials or service account key via `GOOGLE_APPLICATION_CREDENTIALS`.

