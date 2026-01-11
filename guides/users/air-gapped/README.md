# Air-Gapped Usage

Use this guide to run terraquote without direct internet access. The workflow relies on exporting pricing data from a connected machine, transferring it, and importing it into the air-gapped environment.

- [Setup](setup.md) — What you need in both environments.
- [Pricing Import](pricing-import.md) — Export/import flow and verification.
- Examples: `examples/air-gapped-workflow.sh`.

## High-Level Flow

1. Online: sync pricing cache.
2. Online: export cache and metadata.
3. Transfer: move files via approved channel (USB, artifact mirror).
4. Air-gapped: import cache and verify status.

