---
name: netsuite
description: "Use the pp-netsuite CLI for generic NetSuite work: checking auth, discovering NetSuite REST record metadata, linting SuiteQL, running bounded read-only SuiteQL, formatting results for agents, and building NetSuite record URLs. Trigger when a user asks to query NetSuite through this CLI, replace a provider-specific NetSuite MCP workflow, inspect record fields, or build agent-safe NetSuite data workflows."
---

# NetSuite CLI

Use the local `netsuite` binary as the source of truth. Prefer CLI calls over
MCP assumptions when the user needs a portable, provider-independent NetSuite
workflow.

## Workflow

1. Check setup first:

```bash
netsuite doctor
netsuite doctor --live --format json
```

2. Discover before querying. For writing SuiteQL, use `--suiteql` to get the
   real SuiteQL column names (the default `columns` shows REST-dialect names,
   which differ):

```bash
netsuite records --filter customer --format json
netsuite columns customer --format json            # REST metadata-catalog names
netsuite columns transaction --suiteql --format json   # SuiteQL column names (samples 1 row)
```

3. Lint ad-hoc SuiteQL before running it:

```bash
netsuite lint --sql "SELECT id FROM transaction WHERE ROWNUM <= 10" --format json
```

4. Run bounded read-only SuiteQL:

```bash
netsuite query --sql "SELECT id, tranid FROM transaction WHERE ROWNUM <= 10" --format json
```

5. Use compact/fielded output for agent loops:

```bash
netsuite query --file query.suiteql --fields id,tranid,amount --format ndjson
```

## Guardrails

- Never ask the CLI to run DML or DDL. It is intentionally read-only.
- Keep `--limit` bounded. Default is `1000`. For large pulls, set an explicit
  `--limit` high enough for the full set and add a stable `ORDER BY` (offset
  pages are otherwise unordered). A default-limit truncation exits `6` rather
  than silently returning a partial page; use `--meta` to read `has_more`
  programmatically, `--allow-partial` to opt into a capped result.
- Saved searches and reports are NOT available via this CLI (no public REST
  endpoint without a deployed RESTlet). Re-express them as SuiteQL.
- Treat raw SuiteQL as the last-resort path after metadata discovery. See
  `references/oracle-guidance.md`.
- Do not print or summarize secrets from env files.
- When returning NetSuite records to humans, prefer names/document numbers and
  clickable URLs over internal numeric IDs unless the ID is needed.

## References

- Read `references/oracle-guidance.md` when mapping Oracle's official NetSuite
  agent rules to this CLI.
- Read `references/suiteql-patterns.md` when writing or reviewing SuiteQL.
