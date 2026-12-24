# ACT-44 · Annual spreadsheet percentages

[Register](../../README.md) · [Shared / actions](../../actions.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Keep missing comparisons distinct from actual zero change.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[YearReportSheet](../../../../actions/spreadsheets.go#L42)

## Formula and rounding

Annual XLSX uses [REP-09](../reports/REP-09-annual-report-windows.md) through [REP-11](../reports/REP-11-year-over-year-change.md) for every row and the total. Write numeric year-on-year percentages directly, leaving an absent percentage blank.

## Expected calculation and worked example

Two comparable years at 500 each give a numeric 0% change.

## Edge cases

A missing comparison leaves an empty cell.

## Tests

See [spreadsheets](../../../../tests/feature/spreadsheets_test.go) for the related workflow. Coverage of the exact example and boundary above has not been established.
