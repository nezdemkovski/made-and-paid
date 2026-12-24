# SUP-20 · Spreadsheet cell coordinates

[Register](../../README.md) · [Shared / services](../../support.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Translate zero-based positions into spreadsheet references.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[spreadsheet.go](../../../../support/spreadsheet/spreadsheet.go#L199)

## Formula and rounding

Convert zero-based column i to letters by repeatedly taking (n − 1) mod 26 and replacing n with floor((n − 1) / 26), starting at i + 1. Prepend each letter and append the one-based row. Column 26 is AA.

## Expected calculation and worked example

Column index 26 and row index 4 produce AA5.

## Edge cases

Check the transition from column 701 at ZZ to 702 at AAA.

## Tests

Related scenarios: [test](../../../../support/spreadsheet/spreadsheet_test.go#L48).
