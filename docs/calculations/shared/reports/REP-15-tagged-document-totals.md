# REP-15 · Tagged document totals

[Register](../../README.md) · [Shared / reports](../../reports.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 24 December 2026 against `c569ad6` · [Refactor review](../../reviews.md#financial-calculation-refactor--24-december-2026)

## Purpose

Combine entries for one document while retaining its most recent date.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[Tag](../../../../support/tax/reports/tag_year.go#L53)

## Formula and rounding

The tag chart uses [REP-09](REP-09-annual-report-windows.md). Totals and documents cover only the selected year. Sum entries sharing kind and ID and keep the latest date. The annual tag breakdown covers all groups.

## Expected calculation and worked example

Payments of 40 on 5 March and 60 on 20 March for the same tagged invoice give a single 100 row dated 20 March.

## Edge cases

Check matching numeric IDs belonging to different document kinds.

## Tests

Direct coverage in [distinct documents with matching IDs](../../../../support/tax/reports/tag_year_test.go#L32).

Related suite examples: [year-on-year comparisons](../../../../tests/feature/reports_test.go#L212), [goals](../../../../tests/feature/reports_test.go#L351), [MCP](../../../../tests/feature/mcp_reports_test.go#L11).
