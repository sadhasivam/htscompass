---
type: Data Source
title: USITC HTS CSV
description: Downloaded U.S. Harmonized Tariff Schedule CSV used as the MVP reference source.
resource: https://hts.usitc.gov/export
tags: [usitc, hts, csv, tariff-source]
timestamp: 2026-07-01T00:00:00-04:00
---

# USITC HTS CSV

## Source

The MVP uses a downloaded CSV export from the U.S. International Trade Commission HTS export site.

The source file is treated as official reference input for the local validation database.

## Expected Columns

```csv
HTS Number,Indent,Description,Unit of Quantity,General Rate of Duty,Special Rate of Duty,Column 2 Rate of Duty,Quota Quantity,Additional Duties
```

## Example Rows

```csv
"0101.21.00.10","3","Males","[""No.""]","","","","",""
"0101.21.00.20","3","Females","[""No.""]","","","","",""
```

## Import Rules

- Treat all columns as strings during CSV import.
- Normalize `HTS Number` by removing non-digits.
- Preserve duty fields exactly as imported.
- Do not parse duty expressions in the MVP.
- Do not assume blank duty fields mean zero duty without separate business logic.

## Related Concepts

- [DuckDB HTS Table](../tables/hts_code.md)
- [Import Runbook](../runbooks/import-csv.md)
- [Project Overview](../project/hts-validator.md)

