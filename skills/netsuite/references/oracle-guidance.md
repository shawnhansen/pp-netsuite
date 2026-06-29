# Oracle Guidance Adapted For This CLI

Source: Oracle NetSuite SuiteCloud SDK agent skills, especially
`netsuite-ai-connector-instructions`. Oracle publishes these skills under the
Universal Permissive License (UPL), Version 1.0.

## CLI Tool Order

Oracle's connector skill prioritizes:

1. Reports
2. Saved searches
3. Record metadata and record operations
4. Custom SuiteQL as the last resort

This CLI does not yet run reports or saved searches generically because those
surfaces vary by account and role. Preserve the spirit of the rule:

- Discover record metadata first with `netsuite records` and `netsuite columns`.
- Use existing account-specific reports or saved searches when a local workflow
  documents them.
- Use `netsuite query` for bounded read-only SuiteQL when discovery shows it is
  the right tool.

## SuiteQL Safety Rules

- Run `netsuite lint` before live ad-hoc queries.
- Keep ad-hoc queries bounded with `ROWNUM <= N`, `FETCH FIRST N ROWS ONLY`, or
  CLI `--limit`.
- Use `NVL`/`COALESCE` when aggregating nullable amount or quantity fields.
- Prefer explicit date parsing such as `TO_DATE('2026-06-28', 'YYYY-MM-DD')`.
- For financial posting analysis, verify whether the account requires
  `posting = 'T'`, `approvalstatus = 2`, subsidiary filters, accounting-period
  filters, or currency rules.

## Output Rules

- Use `--format json` or `--format ndjson` for agents.
- Use `--fields` or `--compact` to reduce token spend.
- Build record links with `netsuite url <record-type> <id>` when presenting
  transaction or entity references to a human.
- Avoid showing internal IDs as the primary human-facing label.

## Error Recovery

- If auth fails, run `netsuite doctor --live --format json`.
- If a SuiteQL query fails, inspect record metadata with `records`/`columns`
  before editing field names from memory. Some SuiteQL-only tables are not REST
  record types; in that case, use the NetSuite Records Browser or account-local
  schema documentation.
- If a query returns exactly the limit and more rows may exist, rerun with a
  narrower predicate or an explicit pagination plan.
