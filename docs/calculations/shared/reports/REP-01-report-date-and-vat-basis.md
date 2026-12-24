# REP-01 · Report date and VAT basis

[Register](../../README.md) · [Shared / reports](../../reports.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 24 December 2026 against `c569ad6` · [Refactor review](../../reviews.md#financial-calculation-refactor--24-december-2026)

## Purpose

Select the date and VAT treatment used in a report.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[ReportOptionsOf](../../../../actions/reports.go#L280), [documentDate](../../../../support/reportquery/ledger.go#L46)

## Formula and rounding

Default to issue date, excluding VAT for VAT payers and including it for others. Taxable basis uses the supply date when available. Cash flow always includes VAT.

## Expected calculation and worked example

A payer issues an invoice for 121 including 21 VAT on 1 March for a 28 February supply. Default income is 100 in March, while the taxable basis places 100 in February.

## Edge cases

Check a missing supply date and the gross cash-flow override.

## Tests

Related suite examples: [payment currencies](../../../../tests/feature/reports_test.go#L80), [ordering](../../../../tests/feature/reports_test.go#L505), [year boundaries](../../../../tests/feature/reports_test.go#L557), [advances](../../../../tests/feature/reports_test.go#L582).
