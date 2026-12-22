# SuiteQL traps

- `ROWNUM` filters before `ORDER BY` and `GROUP BY` at the same level. For top N, sort in a subquery and apply `ROWNUM` outside, or use `--limit`. Never put `ROWNUM` beside an aggregate.
- Write dates as `TO_DATE('2026-06-01', 'YYYY-MM-DD')` and wrap nullable amounts in `NVL`.
- `BUILTIN.DF(x)` in a grouped query must appear in the `GROUP BY` as the same expression.
- For financial analysis, confirm posting, approval status, subsidiary, period and currency rules for the account first.
- Some SuiteQL tables are not REST record types. Use the NetSuite Records Browser for those.
