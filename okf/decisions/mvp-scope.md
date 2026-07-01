---
type: Architecture Decision
title: MVP Scope Decision
description: Decision to build claimed-code validation only, avoiding classification and enrichment in the first version.
tags: [decision, mvp, scope, validation]
timestamp: 2026-07-01T00:00:00-04:00
---

# MVP Scope Decision

## Decision

Build a claimed-code validation service for U.S. imports.

The MVP validates the HTS code provided by the shipment flow. It does not compute, predict, recommend, or classify HTS codes from product title, product description, images, rulings, or LLM reasoning.

## Rationale

The shipment flow already contains HTS codes. The immediate need is to catch bad or unusable codes before downstream clearance, duty, or compliance processes consume them.

This keeps the first version small:

- One official CSV input
- One DuckDB table
- One main validation API
- One embedded HTML tester

## Explicit Non-Goals

- Product classification
- AI/LLM usage
- CBP CROSS ruling retrieval
- EU TARIC or UK tariff support
- Duty calculation beyond returning imported duty text
- PGA/document determination
- Authentication
- Multi-tenant platform concerns

## Related Concepts

- [Project Overview](../project/hts-validator.md)
- [Architecture](../architecture/mvp-architecture.md)
- [Validate API](../apis/validate-hts.md)

