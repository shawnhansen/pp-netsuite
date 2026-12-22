---
name: netsuite
description: "Use the pp-netsuite CLI for read-only NetSuite work: auth checks, record metadata, SuiteQL lint and query, and record URLs."
---

# NetSuite CLI

Order: `netsuite doctor --live`, then `netsuite records` and `netsuite columns <table> --suiteql`, then `netsuite query`. See `--help` for flags.

- REST field names from plain `columns` differ from SuiteQL names. `--suiteql` samples one row, so it shows populated columns only.
- Pulls over one page need a unique, stable `ORDER BY`. Read `has_more` with `--meta`.
- Saved searches and reports cannot run here. Re-express them as SuiteQL.
- Show people names, document numbers and `netsuite url` links, not internal IDs.
- Never print values from env files.

Patterns and traps: `references/suiteql-patterns.md`.
