# REP-09 · Annual report windows

[Register](../../README.md) · [Shared / reports](../../reports.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Build twelve comparable months, quarters or years.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[reportKeys](../../../../support/tax/reports/periods.go#L90)

## Formula and rounding

The table shows 12 months of one year, 12 quarters over three years or 12 years ending in the selected year. Compare each row with the corresponding period one year earlier.

## Expected calculation and worked example

Choosing quarters for 2026 produces 2024 Q1 through 2026 Q4. The comparison for 2024 Q1 is 2023 Q1.

## Edge cases

Check the first comparison when no earlier entries exist.

## Tests

Related suite examples: [year-on-year comparisons](../../../../tests/feature/reports_test.go#L212), [goals](../../../../tests/feature/reports_test.go#L351), [MCP](../../../../tests/feature/mcp_reports_test.go#L11).
