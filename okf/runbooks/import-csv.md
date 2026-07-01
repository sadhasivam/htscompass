---
type: Runbook
title: Import USITC CSV
description: Operational steps for creating or refreshing the local DuckDB database from a downloaded USITC CSV.
tags: [runbook, import, csv, duckdb]
timestamp: 2026-07-01T00:00:00-04:00
---

# Import USITC CSV

## Command

```bash
htsval import ./hts.csv ./hts.duckdb
```

## Steps

1. Download the current U.S. HTS CSV from the USITC export site.
2. Run the import command with the CSV path and target DuckDB path.
3. Recreate the `hts_code` table for MVP simplicity.
4. Load all fields as strings.
5. Normalize `HTS Number` into `hts_digits`.
6. Create an index on `hts_digits`.
7. Run a smoke test with a known HTS code from the CSV.

## Smoke Test

```bash
curl -s http://localhost:8080/api/lookup/0101210010
```

## Related Concepts

- [USITC HTS CSV](../sources/usitc-hts-csv.md)
- [DuckDB HTS Table](../tables/hts_code.md)
- [Serve Runbook](serve-app.md)

