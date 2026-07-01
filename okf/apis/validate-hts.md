---
type: API
title: Validate HTS API
description: Main endpoint for validating a claimed U.S. import HTS code against the DuckDB reference table.
tags: [api, validation, hts, us-imports]
timestamp: 2026-07-01T00:00:00-04:00
---

# Validate HTS API

## Endpoint

```http
POST /api/validate
```

## Purpose

Validate a claimed U.S. import HTS code from a shipment line.

## Request

```json
{
  "htsCode": "0101.21.00.10",
  "entryDate": "2026-07-01",
  "unitOfMeasure": "No.",
  "shipmentId": "SHP1001",
  "lineId": "1"
}
```

## Required Fields

| Field | Required | Description |
|---|---:|---|
| `htsCode` | Yes | Claimed U.S. import HTS code |

## Optional Fields

| Field | Description |
|---|---|
| `entryDate` | Shipment or entry date, reserved for future historical validation |
| `unitOfMeasure` | Optional shipment unit to compare against imported HTS unit text |
| `shipmentId` | Caller reference |
| `lineId` | Caller line reference |

## Status Values

| Status | Meaning |
|---|---|
| `VALID` | Syntax is valid, code exists, and row is declarable |
| `WARNING` | Code exists but additional duties or unit mismatch requires review |
| `INVALID_SYNTAX` | Input does not normalize to exactly 10 digits |
| `NOT_FOUND` | Normalized code is not present in DuckDB |
| `NOT_DECLARABLE` | Code exists but is not declarable under MVP rule |

## Related Concepts

- [DuckDB HTS Table](../tables/hts_code.md)
- [Project Overview](../project/hts-validator.md)
- [MVP Scope Decision](../decisions/mvp-scope.md)

