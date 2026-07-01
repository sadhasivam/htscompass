---
type: Project
title: U.S. HTS Validator
description: Minimal service for validating claimed U.S. import HTS codes against an imported USITC CSV.
tags: [hts, validation, customs, us-imports]
timestamp: 2026-07-01T00:00:00-04:00
---

# U.S. HTS Validator

## Purpose

Validate U.S. import HTS codes already present on shipment lines.

The service answers:

> Is the submitted U.S. HTS code structurally valid, present in the imported tariff reference data, declarable, and accompanied by useful official metadata?

It does not answer:

> What HTS code should this product have?

## Primary User

A shipment, clearance, data-quality, or compliance workflow that already receives HTS codes from upstream systems and needs a fast validation check.

## MVP Outcome

Given a claimed HTS code such as `0101.21.00.10`, the service normalizes it to `0101210010`, checks it against the local DuckDB table, and returns:

- Validation status
- Official HTS description
- Unit of quantity
- Duty fields as imported
- Any warnings from additional duties or unit mismatch

## Related Concepts

- [MVP Scope Decision](../decisions/mvp-scope.md)
- [Architecture](../architecture/mvp-architecture.md)
- [Validate API](../apis/validate-hts.md)
- [USITC HTS CSV](../sources/usitc-hts-csv.md)

