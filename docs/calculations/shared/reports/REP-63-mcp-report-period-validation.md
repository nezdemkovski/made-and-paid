# REP-63 · MCP report period validation

[Register](../../README.md) · [Shared / reports](../../reports.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Select one unambiguous date range for financial summaries and tag breakdowns.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[period](../../../../actions/mcp_reports.go#L32), [yearLimits](../../../../models/account.go#L106), [report](../../../../actions/mcp_reports.go#L53)

## Formula and rounding

Accept years 1990 through 2100. A supplied month must be 1 through 12, a supplied quarter 1 through 4. Reject an out-of-range year first with ErrYearNotFound. Reject simultaneous month and quarter or out-of-range month or quarter values with INVALID_REPORT_PERIOD before aggregation. Omitting both selects the complete year as period one.

## Expected calculation and worked example

Year 2026 and quarter 2 select 1 April through 30 June. Adding month 4 rejects the request even though April falls in the selected quarter.

## Edge cases

A supplied month of zero differs from an omitted month. An invalid year fails before the month and quarter checks.

## Tests

Related scenarios in [mcp reports](../../../../tests/feature/mcp_reports_test.go#L66). Exact boundary coverage has not been established.
