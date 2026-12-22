# pp-netsuite

Generic read-only NetSuite CLI over REST with token-based OAuth 1.0a. Install with `go install ./cmd/netsuite`, copy `.env.example`, then run `netsuite doctor --live`. Use `netsuite --help` for commands, flags and formats.

- TBA tokens do not expire on a fixed clock, so scheduled runs need no re-auth.
- Saved searches and reports are out of scope: standard REST cannot run them without a deployed, account-specific RESTlet. Re-express them as SuiteQL.
- Writes are out of scope. A write command would need its own name and guard.

Attribution: [docs/sources.md](docs/sources.md).
