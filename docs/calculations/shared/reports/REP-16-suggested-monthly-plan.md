# REP-16 · Suggested monthly plan

[Register](../../README.md) · [Shared / reports](../../reports.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 24 December 2026 against `c569ad6` · [Refactor review](../../reviews.md#financial-calculation-refactor--24-december-2026)

## Purpose

Build a monthly target using the previous year's result and an adjustment.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[GoalPlansOf](../../../../actions/report_goals.go#L127), [adjust](../../../../support/tax/reports/monthly.go#L29)

## Formula and rounding

Suggested plan = rounded actual for the same month last year × (1 + percentage / 100), rounded to a whole unit with a floor of zero. Income and expense percentages are independent.

## Expected calculation and worked example

Last April's income of 125 with a 10% increase yields 137.50, rounded to a target of 138.

## Edge cases

Check an adjustment below −100% and a missing percentage.

## Tests

Related suite examples: [year-on-year comparisons](../../../../tests/feature/reports_test.go#L212), [goals](../../../../tests/feature/reports_test.go#L351), [MCP](../../../../tests/feature/mcp_reports_test.go#L11).
