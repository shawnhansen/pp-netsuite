# AGENTS.md

This repository builds a generic, agent-native NetSuite CLI following
Printing Press conventions.

## Commands

```bash
go test ./...
go build ./cmd/netsuite
go run ./cmd/netsuite --help
```

## Principles

- Keep the CLI account-agnostic. Do not add company-specific SQL, report IDs,
  saved-search IDs, or business rules to the core binary.
- Prefer read-only commands. Any future write command must be explicit,
  separately named, and guarded.
- Preserve agent-native output: JSON, NDJSON, CSV, tables, stable exit codes,
  `--dry-run`, and bounded result sets.
- Follow Oracle NetSuite skill guidance where it applies to a CLI:
  use metadata before ad-hoc SuiteQL, bound every SuiteQL query, avoid leaking
  internal IDs to humans unless explicitly requested, and never print secrets.
- Keep Oracle-derived skill material attributed in docs/sources.md.

