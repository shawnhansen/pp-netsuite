# Sources

This CLI is implemented from first principles against NetSuite REST Web Services
instead of depending on the `suiteql` npm package used by some legacy apps.

Primary public sources reviewed:

- Oracle NetSuite SuiteCloud SDK agent skills:
  `https://github.com/oracle/netsuite-suitecloud-sdk/tree/master/packages/agent-skills`
- Oracle skill used most directly:
  `packages/agent-skills/netsuite-ai-connector-instructions/SKILL.md`
- SuiteCloud Agent Skills README:
  `packages/agent-skills/README.md`
- Printing Press:
  `https://printingpress.dev`
- CLI Printing Press repository:
  `https://github.com/mvanhorn/cli-printing-press`

Oracle's skill material is licensed under the Universal Permissive License
(UPL), Version 1.0. This repository adapts the operational guidance rather than
vendoring the full Oracle skill text.

Current upstream snapshots checked during initial scaffold:

- `oracle/netsuite-suitecloud-sdk` master HEAD:
  `b3ff2a960eb4e2f39d645ba10789d7d583fbf051`
- `mvanhorn/cli-printing-press` HEAD:
  `a264fd5eae790ea66a7769e0fe42b940ec8de9b4`

