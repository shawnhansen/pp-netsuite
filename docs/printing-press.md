# Printing Press Notes

Target package shape:

- Binary: `netsuite` or `netsuite-pp-cli`
- Category: business / erp / finance
- Companion skill: `skills/netsuite`
- MCP optional: expose the same read-only commands after the CLI is stable

Agent-native behaviors already present:

- `doctor` command with live smoke check
- Bounded `query` command
- `lint` command for SuiteQL safety before live calls
- `records` and `columns` discovery commands through REST metadata catalog
- JSON, NDJSON, CSV, table output
- `--compact`, `--fields`, `--dry-run`, stable exit codes
- Credentials via env, no secret printing

Future Printing Press hardening:

- Add a local SQLite metadata cache for REST metadata-catalog records/fields.
- Add named saved query packs without making them account-specific.
- Add MCP server generated from the same command contracts.
- Add dogfood fixtures and golden output tests.
- Add a `sync metadata` command once the table metadata queries are verified
  across several NetSuite accounts.
