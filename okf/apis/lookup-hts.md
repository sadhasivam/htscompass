---
type: API
title: Lookup HTS API
description: Supporting endpoint for retrieving the imported HTS metadata for a single code.
tags: [api, lookup, hts]
timestamp: 2026-07-01T00:00:00-04:00
---

# Lookup HTS API

## Endpoint

```http
GET /api/lookup/{htsCode}
```

## Purpose

Return the imported HTS metadata for a code without producing a full validation decision.

## Behavior

1. Normalize `{htsCode}` by removing all non-digits.
2. If normalized code is not 10 digits, return HTTP `400`.
3. Query [hts_code](../tables/hts_code.md) by `hts_digits`.
4. If no row exists, return HTTP `404`.
5. Return the commodity metadata exactly as stored.

## Related Concepts

- [DuckDB HTS Table](../tables/hts_code.md)
- [Validate API](validate-hts.md)

