# SUP-18 · Spreadsheet row mapping

[Register](../../README.md) · [Shared / services](../../support.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Align imported cells with normalized column names.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[csv.go](../../../../support/spreadsheet/csv.go#L16)

## Formula and rounding

Ignore blank rows, take trimmed lowercase headers from the first remaining row and key each record by header position. Short rows fill missing values with empty strings. Extra fields are ignored and later duplicate keys win.

## Expected calculation and worked example

A header containing Name and Amount followed by a row containing only Ada yields name = Ada and amount = empty.

## Edge cases

Check that a repeated normalized header uses the later column’s value.

## Tests

Related scenarios: [test](../../../../support/spreadsheet/spreadsheet_test.go#L74).
