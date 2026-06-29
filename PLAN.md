# pp-netsuite — reliability & completeness plan

Goal: make this CLI trustworthy for **unattended** NetSuite reads (cron, agents)
and complete enough to replace the OAuth-2.0 MCP for the SuiteQL-expressible
surface, then publish on printingpress.dev.

Why it exists: TBA (OAuth 1.0a) tokens don't expire on a 7-day clock like the
MCP's OAuth 2.0 flow, so scheduled runs keep working without re-auth.

## P0 — silent-truncation footguns (would corrupt ETL on first run)

1. **Detect & surface truncation.** `query` discarded the pagination meta, so a
   result capped at the default limit looked identical to a complete one. Now:
   - default-limit truncation **fails loud** (exit `ExitTruncated=6`) unless
     `--allow-partial`;
   - explicit `--limit` truncation warns on stderr (intentional cap, not fatal);
   - `--meta` wraps output as `{meta:{rows_returned,has_more,limit,offset}, rows}`.
2. **Unstable offset pagination.** Multi-page pulls (`--limit` > page size) of a
   query with no `ORDER BY` can return duplicate/missing rows across pages.
   `query` now warns when it will paginate without a stable `ORDER BY`.

## P1 — unattended reliability

3. **Retry with backoff** on 429 / 5xx / network errors, honoring `Retry-After`.
   Each attempt re-signs (fresh nonce/timestamp) so retries don't trip NetSuite's
   nonce-reuse rejection. NetSuite throttles SuiteQL under concurrency governance;
   without this a single 429 kills a scheduled run.
4. **Configurable timeout** via `--timeout` / `NETSUITE_TIMEOUT_SECONDS`
   (default 60s) for large SuiteQL pages.

## P2 — completeness for agents writing SuiteQL

5. **`columns --suiteql`** samples one row (`SELECT * ... FETCH FIRST 1 ROW`) and
   lists the real SuiteQL column names. The existing `columns` hits the REST
   `metadata-catalog`, whose field names differ from the SuiteQL dialect — wrong
   names for writing queries. (Sampling only shows populated columns; documented.)

## Deliberately out of scope (documented, not built)

- **Saved searches / reports** (`runSavedSearch`, `runReport`): NetSuite has no
  public REST endpoint to run a saved search or report by ID — it requires a
  deployed RESTlet, which is account-specific and breaks the "account-agnostic
  core" rule. Most saved searches are re-expressible as SuiteQL, and
  saved-search APIs also return unresolved internal IDs. Upgrade path: a
  separate, opt-in `restlet` subcommand pointed at a user-deployed script.
- **Writes** (`createRecord`/`updateRecord`): CLI is read-only by charter. A
  future write command must be separately named and guarded (per AGENTS.md).

## Tests

Retry (429→200, persistent-500 give-up) via httptest; `HasOrderBy`; truncation
guard. No new dependencies.
