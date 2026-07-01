---
type: Runbook
title: Serve HTS Validator
description: Operational steps for running the local HTS validator HTTP service.
tags: [runbook, serve, go, chi]
timestamp: 2026-07-01T00:00:00-04:00
---

# Serve HTS Validator

## Command

```bash
htsval serve ./hts.duckdb
```

## Default Address

```text
http://localhost:8080
```

## Routes

| Route | Purpose |
|---|---|
| `GET /` | Embedded HTML tester |
| `GET /health` | Health check |
| `GET /api/lookup/{htsCode}` | Return imported HTS metadata |
| `POST /api/validate` | Validate claimed HTS code |

## Manual Validation Test

```bash
curl -s \
  -H 'content-type: application/json' \
  -d '{"htsCode":"0101.21.00.10","unitOfMeasure":"No."}' \
  http://localhost:8080/api/validate
```

## Related Concepts

- [Validate API](../apis/validate-hts.md)
- [Lookup API](../apis/lookup-hts.md)
- [Architecture](../architecture/mvp-architecture.md)

