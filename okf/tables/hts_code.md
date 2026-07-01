---
type: DuckDB Table
title: hts_code
description: Normalized DuckDB table containing imported USITC HTS CSV rows.
tags: [duckdb, table, hts, validation]
timestamp: 2026-07-01T00:00:00-04:00
---

# hts_code

## Purpose

`hts_code` is the local validation table used by the API. Each row represents one imported HTS row from the USITC CSV with normalized code fields.

## Schema

| Column | Type | Description |
|---|---|---|
| `hts_number` | `text` | Original formatted HTS number, such as `0101.21.00.10` |
| `hts_digits` | `text` | Digits-only normalized code, primary key |
| `chapter` | `text` | First 2 digits |
| `heading` | `text` | First 4 digits |
| `subheading` | `text` | First 6 digits |
| `hts8` | `text` | First 8 digits |
| `indent` | `integer` | Imported HTS indentation level |
| `description` | `text` | Official description from CSV |
| `unit_of_quantity` | `text` | Unit list as imported, for example `["No."]` |
| `general_rate_of_duty` | `text` | General duty text as imported |
| `special_rate_of_duty` | `text` | Special duty text as imported |
| `column2_rate_of_duty` | `text` | Column 2 duty text as imported |
| `quota_quantity` | `text` | Quota text as imported |
| `additional_duties` | `text` | Additional duties text as imported |
| `is_declarable` | `boolean` | MVP flag set when normalized code has 10 digits |
| `imported_at` | `timestamp` | Local import timestamp |

## Normalization

```text
0101.21.00.10 -> 0101210010
```

## MVP Declarable Rule

```text
is_declarable = length(hts_digits) == 10
```

## Related Concepts

- [USITC HTS CSV](../sources/usitc-hts-csv.md)
- [Validate API](../apis/validate-hts.md)
- [Lookup API](../apis/lookup-hts.md)

