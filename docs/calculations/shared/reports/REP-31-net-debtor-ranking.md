# REP-31 · Net debtor ranking

[Register](../../README.md) · [Shared / reports](../../reports.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Estimate the net portion of a customer's outstanding balance.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[Debtor](../../../../support/tax/reports/ranking.go#L23), [debtor selection](../../../../support/reportquery/rankings.go#L30)

## Formula and rounding

Debtors include open and sent invoices and corrections with nonzero payable. Amount = local net × payable / total at currency precision. A zero total gives net. Overdue requires a due date before today.

## Expected calculation and worked example

An open invoice for 1,210 including VAT 210 with 363 payable contributes 1,000 × 363 / 1,210 = 300.

## Edge cases

Check a zero total and a debt due today in overdue-only mode.

## Tests

See [advance and due-date boundaries](../../../../tests/feature/report_queries_test.go#L34).

See [reports](../../../../tests/feature/reports_test.go#L324) for the related workflow. Coverage of the exact example and boundary above has not been established.
