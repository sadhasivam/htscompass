---
type: Knowledge Bundle
title: HTS Validator OKF Bundle
description: Agent-readable project knowledge for the minimal U.S. HTS code validation service.
tags: [okf, hts, customs, duckdb, go, chi]
timestamp: 2026-07-01T00:00:00-04:00
---

# HTS Validator OKF Bundle

This bundle describes the minimal U.S. HTS validation project.

The application validates a claimed U.S. import HTS code from shipment data. It does not classify products or predict HS codes from descriptions.

## Concepts

| Concept | Description |
|---|---|
| [Project Overview](project/hts-validator.md) | Product boundary, users, and MVP intent |
| [MVP Scope Decision](decisions/mvp-scope.md) | Why the MVP avoids classification and multi-country support |
| [Architecture](architecture/mvp-architecture.md) | Go, chi, DuckDB, embedded HTML, and validation flow |
| [USITC HTS CSV](sources/usitc-hts-csv.md) | Official CSV source and expected columns |
| [DuckDB HTS Table](tables/hts_code.md) | Normalized table used for validation |
| [Validate API](apis/validate-hts.md) | Main validation endpoint contract |
| [Lookup API](apis/lookup-hts.md) | Supporting lookup endpoint contract |
| [Import Runbook](runbooks/import-csv.md) | Steps to load a downloaded CSV into DuckDB |
| [Serve Runbook](runbooks/serve-app.md) | Steps to run the local HTTP service |
| [Change Log](log.md) | Chronological knowledge updates |

## Related Project Files

- [../CLAUDE.md](../CLAUDE.md)

