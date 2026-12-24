# REP-19 · MCP report totals

[Register](../../README.md) · [Shared / reports](../../reports.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Keep the headline result independent of the page of tag details.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[report](../../../../actions/mcp_reports.go#L53), [MCPTagBreakdownOf](../../../../actions/mcp_reports.go#L121), [MCPGoalProgressOf](../../../../actions/mcp_reports.go#L204)

## Formula and rounding

MCP uses monthly sums for period totals. The tag breakdown uses individual entries, sorts by ID and retains the overall total across pages. Goals expose annual totals from [REP-18](REP-18-goal-difference-and-fulfilment.md).

## Expected calculation and worked example

Two income tags with IDs 2 and 7 worth 80 and 120 appear in ID order with an overall income of 200.

## Edge cases

Check a page beyond the last tag while retaining the overall result.

## Tests

See [mcp reports](../../../../tests/feature/mcp_reports_test.go) for the related workflow. Coverage of the exact example and boundary above has not been established.
