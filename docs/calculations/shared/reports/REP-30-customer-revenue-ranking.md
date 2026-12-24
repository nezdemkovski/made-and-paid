# REP-30 · Customer revenue ranking

[Register](../../README.md) · [Shared / reports](../../reports.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 24 December 2026 against `c569ad6` · [Refactor review](../../reviews.md#financial-calculation-refactor--24-december-2026)

## Purpose

Account for advances without adding them again to the final invoice contribution.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[rankingRows](../../../../actions/report_rankings.go#L14), [Customer](../../../../support/tax/reports/ranking.go#L17), [customer selection](../../../../support/reportquery/rankings.go#L18)

## Formula and rounding

Customers include non-cancelled invoices and corrections plus pro formas leading to final invoices. Subtract VAT and the converted advance associated with such a pro forma from the local total. Paid-only excludes pro formas and skips the advance subtraction.

## Expected calculation and worked example

An eligible final invoice of 1,210 including 210 VAT and an associated converted advance of 300 contributes 700 to its customer before adding any separate pro forma entry.

## Edge cases

Check the paid-only branch where pro formas and advance subtraction are both skipped.

## Tests

See [advance and due-date boundaries](../../../../tests/feature/report_queries_test.go#L34).

See [net sales, corrections and grouped totals](../../../../tests/feature/report_amounts_test.go#L134).

See [reports](../../../../tests/feature/reports_test.go#L324) for the related workflow. Coverage of the exact example and boundary above has not been established.
