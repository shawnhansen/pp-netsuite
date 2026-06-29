# SuiteQL Patterns

## Metadata Discovery

```bash
netsuite records --filter customer --format json
netsuite columns customer --format json
```

## Bounded Lookup

```sql
SELECT id, tranid, trandate
FROM transaction
WHERE ROWNUM <= 25
ORDER BY trandate DESC
```

## Date Predicate

```sql
SELECT id, tranid, trandate
FROM transaction
WHERE trandate >= TO_DATE('2026-06-01', 'YYYY-MM-DD')
  AND trandate <= TO_DATE('2026-06-28', 'YYYY-MM-DD')
  AND ROWNUM <= 1000
```

## Aggregation

```sql
SELECT entity, SUM(NVL(foreignamount, 0)) AS total_foreign_amount
FROM transactionline
WHERE ROWNUM <= 1000
GROUP BY entity
```

## Agent Output

Prefer:

```bash
netsuite query --file query.suiteql --fields id,tranid,total --format ndjson
```

Use CSV only when the next step is a spreadsheet or durable file handoff.
