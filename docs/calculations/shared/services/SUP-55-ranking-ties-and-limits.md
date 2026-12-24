# SUP-55 · Ranking ties and limits

[Register](../../README.md) · [Shared / services](../../support.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 24 December 2026 against `c569ad6` · [Refactor review](../../reviews.md#financial-calculation-refactor--24-december-2026)

## Purpose

Keep group names and ties stable when producing a ranked list.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[ranking_totals.go](../../../../support/tax/reports/ranking_totals.go#L26), [ranking_totals.go](../../../../support/tax/reports/ranking_totals.go#L45)

## Formula and rounding

Rank by nonzero subject ID or, when unavailable, by name. Retain the first encountered name. Round each group total and drop amounts at or below zero. Sort descending with stable ties. Only a strictly positive limit truncates the result.

## Expected calculation and worked example

Two groups that round to 100.00 each stay in first-seen order. A limit of one keeps the first group.

## Edge cases

Check that zero limit returns all qualifying rows.

## Tests

Related workflow: [reports_test.go](../../../../tests/feature/reports_test.go#L324). Coverage of the exact example and boundary above has not been established.
