# DATE-16 · MCP invoice resume date preview

[Register](../../README.md) · [Shared / schedules](../../operations.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Show the first eligible issue date when an assistant resumes a paused recurring invoice.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[MCPPreviewInvoiceSchedule](../../../../actions/mcp_document_write_templates.go#L172)

## Formula and rounding

For a paused, unfinished recurring schedule, calculate the suggested resume date and replace it with an explicit next occurrence when provided. Reject dates before company today or strictly after the optional schedule end. Equality is allowed at either boundary.

## Expected calculation and worked example

With today 10 June and end 30 June, an explicit 30 June replaces a suggested 15 June. A request for 1 July fails.

## Edge cases

Pausing returns no proposed next date. Asking to activate an already active schedule fails before calculating a date.

## Tests

Related scenarios in [mcp documents write](../../../../tests/feature/mcp_documents_write_test.go#L49). Exact boundary coverage has not been established.
