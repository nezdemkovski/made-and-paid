# REP-17 · Planned and actual profit

[Register](../../README.md) · [Shared / reports](../../reports.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 24 December 2026 against `c569ad6` · [Refactor review](../../reviews.md#financial-calculation-refactor--24-december-2026)

## Purpose

Compare monthly planned profit with realized profit on the chosen basis.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[GoalsOf](../../../../actions/report_goals.go#L53)

## Formula and rounding

Use the chosen goal basis for 12 months of actuals. Missing plans default to zero. A plan exists when any planned income or expense is nonzero. Planned and actual profit each equal income less expenses.

## Expected calculation and worked example

Planned income of 900 and costs of 300 give 600 profit. Actual income of 800 and costs of 350 give 450.

## Edge cases

Check whether a nonzero expense plan alone establishes a plan.

## Tests

Direct coverage in [goal series](../../../../support/tax/reports/goals_test.go#L5).

Related suite examples: [year-on-year comparisons](../../../../tests/feature/reports_test.go#L212), [goals](../../../../tests/feature/reports_test.go#L351), [MCP](../../../../tests/feature/mcp_reports_test.go#L11).
