# REP-18 · Goal difference and fulfilment

[Register](../../README.md) · [Shared / reports](../../reports.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 24 December 2026 against `c569ad6` · [Refactor review](../../reviews.md#financial-calculation-refactor--24-december-2026)

## Purpose

Explain whether progress is favorable for each goal type.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[goalTab.row](../../../../support/tax/reports/goals.go#L41)

## Formula and rounding

Difference = actual − plan. Fulfilment = 100 × actual / plan to two decimals, absent for zero plan. Falling behind means exceeding planned expenses or missing planned income or profit. Recalculate annual metrics from rounded monthly sums.

## Expected calculation and worked example

Actual expenses of 240 against a plan of 200 give +40 difference and 120.00% fulfilment, marked behind.

## Edge cases

Check a zero plan and verify the annual ratio uses totals instead of averaging percentages.

## Tests

Direct coverage in [annual totals with large values](../../../../support/tax/reports/goals_test.go#L17).

Related suite examples: [year-on-year comparisons](../../../../tests/feature/reports_test.go#L212), [goals](../../../../tests/feature/reports_test.go#L351), [MCP](../../../../tests/feature/mcp_reports_test.go#L11).
