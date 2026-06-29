# pp-netsuite

Generic, agent-native NetSuite CLI for read-only discovery and SuiteQL access.

This is meant to be more portable than a provider-specific NetSuite MCP setup:
the CLI uses standard NetSuite REST Web Services with token-based OAuth 1.0a,
returns compact machine-readable output, and can be called by any local agent.

## Install

```bash
go install ./cmd/netsuite
```

For local development:

```bash
go run ./cmd/netsuite --help
go test ./...
```

## Configure

Preferred environment variables:

```bash
NETSUITE_ACCOUNT_ID=1234567_SB1
NETSUITE_CONSUMER_KEY=...
NETSUITE_CONSUMER_SECRET=...
NETSUITE_TOKEN_ID=...
NETSUITE_TOKEN_SECRET=...
```

Optional:

```bash
NETSUITE_REST_BASE_URL=https://1234567-sb1.suitetalk.api.netsuite.com/services/rest
NETSUITE_WEB_BASE_URL=https://system.netsuite.com
```

The CLI loads `.env` and `.env.local` from the current directory when present.
It also accepts the legacy Conductor-style aliases: `ACCOUNT_ID`,
`CONSUMER_KEY`, `CONSUMER_SECRET`, `TOKEN_ID`, `TOKEN_SECRET`, and
`COMPANY_URL`.

## Commands

```bash
netsuite doctor
netsuite doctor --live

netsuite lint --sql "SELECT id FROM transaction WHERE ROWNUM <= 5"
netsuite query --sql "SELECT id, tranid FROM transaction WHERE ROWNUM <= 5" --format json
netsuite query --file ./queries/customers.suiteql --limit 5000 --format csv

# Large pulls: raise --limit and add a stable ORDER BY; --meta makes
# completeness machine-readable for unattended callers.
netsuite query --sql "SELECT id, tranid FROM transaction ORDER BY id" --limit 50000 --meta

netsuite records --filter customer --limit 20
netsuite columns customer --limit 50              # REST metadata-catalog field names
netsuite columns transaction --suiteql            # real SuiteQL column names (sampled)
netsuite url sales-order 12345
```

### Truncation safety

`query` never silently returns a capped page:

- Hitting the **default** `--limit` while more rows exist **fails loud**
  (exit `6`). Raise `--limit`, narrow the query, or pass `--allow-partial`.
- An **explicit** `--limit` is an intentional cap and only warns on stderr.
- `--meta` wraps output as `{meta: {rows_returned, has_more, limit, offset}, rows}`.
- Multi-page pulls without `ORDER BY` warn, since NetSuite offset windows are
  unordered (duplicate/missing rows otherwise).

### Reliability (unattended runs)

- Automatic retry with backoff on `429`/`5xx`/network errors, honoring
  `Retry-After`. Each retry re-signs (fresh OAuth nonce/timestamp).
- Per-request timeout via `--timeout` seconds or `NETSUITE_TIMEOUT_SECONDS`
  (default 60).
- TBA (OAuth 1.0a) tokens don't expire on a fixed clock, so scheduled runs keep
  working without re-auth.

Output formats:

```bash
--format auto      # table in terminals, JSON when piped
--format table
--format json
--format ndjson    # jsonl is accepted
--format csv
--fields id,tranid,amount
--compact
```

## Safety

- Read-only SuiteQL only: `SELECT`/`WITH`.
- DML/DDL keywords are rejected before any NetSuite request.
- Multiple SQL statements are rejected.
- Result sets are bounded by `--limit`, default `1000`; truncation is surfaced,
  never silent (see Truncation safety above).
- `doctor` never prints secrets.
- NetSuite HTTP errors include clean details without dumping auth headers.
- Metadata discovery uses NetSuite REST `record/v1/metadata-catalog`; the
  `tables` command is a compatibility alias for `records`.

## Out of scope (by design)

- **Saved searches and reports** are not runnable through standard NetSuite REST
  (they need a deployed RESTlet, which is account-specific). Re-express them as
  SuiteQL, or add an opt-in `restlet` command pointed at your own script.
- **Writes** (`createRecord`/`updateRecord`): the CLI is read-only. Any future
  write command must be separately named and guarded.

Exit codes: `0` ok, `2` usage, `3` config, `4` auth, `5` NetSuite, `6` truncated,
`7` unsafe SuiteQL.

## Agent Skill

The repo includes `skills/netsuite`, a compact agent skill for using the CLI.
It adapts Oracle NetSuite's public SuiteCloud Agent Skills guidance to this
CLI-first workflow.

Use it when packaging this through Printing Press or installing the CLI into an
agent runtime.

## Sources

See [docs/sources.md](docs/sources.md).
