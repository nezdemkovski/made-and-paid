# SUP-19 · Spreadsheet numeric styles

[Register](../../README.md) · [Shared / services](../../support.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Preserve numeric data while applying export-specific display rules.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[spreadsheet.go](../../../../support/spreadsheet/spreadsheet.go#L76), [spreadsheet.go](../../../../support/spreadsheet/spreadsheet.go#L169)

## Formula and rounding

Decimal-comma CSV replaces the first dot only in numeric cells. XLSX keeps the numeric string and selects style 2 for exactly two fractional digits, otherwise 0. Add one for bold headers or enabled final rows. Omit empty cells.

## Expected calculation and worked example

A numeric 12.30 becomes 12,30 in decimal-comma CSV. The same value in a bold XLSX header gets style 3.

## Edge cases

Check that a text cell containing 12.30 keeps its dot.

## Tests

Related scenarios: [test](../../../../support/spreadsheet/spreadsheet_test.go#L19).
