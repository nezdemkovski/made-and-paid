# ACT-63 · MCP page bounds

[Register](../../README.md) · [Shared / actions](../../actions.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Limit each result page and stop unbounded traversal.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[mcpPage](../../../../actions/mcp.go#L25), [MCPUninvoicedContacts](../../../../actions/mcp_workspace.go#L42)

## Formula and rounding

MCP pages use 25 items. Treat page zero as one, reject negative numbers or numbers above 10,000, and suppress further pages at 10,000. The uninvoiced-contact query reads one extra record to detect more results.

## Expected calculation and worked example

Page zero maps to one. A probe returning 26 rows displays 25 and signals another page.

## Edge cases

Page 10,000 cannot advertise a next page.

## Tests

[Contact pagination](../../../../tests/feature/mcp_test.go#L164) returns 25 then one for 26 active contacts and checks both `has_more` values. The maximum-page guard is a source check.
