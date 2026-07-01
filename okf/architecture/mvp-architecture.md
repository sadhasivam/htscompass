---
type: Architecture
title: MVP Architecture
description: Minimal local architecture for importing USITC CSV data and validating HTS codes through a Go HTTP service.
tags: [architecture, go, chi, duckdb, html]
timestamp: 2026-07-01T00:00:00-04:00
---

# MVP Architecture

## Components

| Component | Technology | Responsibility |
|---|---|---|
| CLI import command | Go | Load downloaded USITC CSV into DuckDB |
| HTTP server | Go + chi | Serve UI and API endpoints |
| Embedded database | DuckDB | Store normalized HTS reference rows |
| Embedded UI | HTML | Simple browser-based validation tester |
| Validation service | Go | Normalize code, query DuckDB, produce status |

## Flow

```mermaid
flowchart TD
    A["Downloaded USITC CSV"] --> B["htsval import"]
    B --> C["DuckDB hts_code table"]
    C --> D["htsval serve"]
    D --> E["POST /api/validate"]
    E --> F["Validation response"]
```

## Runtime Commands

```bash
htsval import ./hts.csv ./hts.duckdb
htsval serve ./hts.duckdb
```

## Related Concepts

- [USITC HTS CSV](../sources/usitc-hts-csv.md)
- [DuckDB HTS Table](../tables/hts_code.md)
- [Validate API](../apis/validate-hts.md)
- [Import Runbook](../runbooks/import-csv.md)

