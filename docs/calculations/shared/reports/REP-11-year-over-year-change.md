# REP-11 · Year-over-year change

[Register](../../README.md) · [Shared / reports](../../reports.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 24 December 2026 against `c569ad6` · [Refactor review](../../reviews.md#financial-calculation-refactor--24-december-2026)

## Purpose

Measure growth or decline against the magnitude of the prior value.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[percent](../../../../support/tax/reports/periods.go#L164)

## Formula and rounding

Year-on-year change for income, expenses and result = 100 × (current − prior) / absolute prior, to two decimals. A zero baseline yields no percentage.

## Expected calculation and worked example

Moving from a loss of 200 to a loss of 50 gives (−50 + 200) / 200 × 100 = +75.00%.

## Edge cases

Check a zero baseline, which should show no percentage.

## Tests

Direct coverage in [year comparisons](../../../../support/tax/reports/year_test.go#L5).

Related suite examples: [year-on-year comparisons](../../../../tests/feature/reports_test.go#L212), [goals](../../../../tests/feature/reports_test.go#L351), [MCP](../../../../tests/feature/mcp_reports_test.go#L11).
