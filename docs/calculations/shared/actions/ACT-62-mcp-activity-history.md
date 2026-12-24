# ACT-62 · MCP activity history

[Register](../../README.md) · [Shared / actions](../../actions.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Keep the ten most recent activities.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[RecordMCPActivity](../../../../actions/connected_apps.go#L123)

## Formula and rounding

MCP activity prepends the newest item then deletes zero-based index 10, retaining the ten most recent entries under normal operation.

## Expected calculation and worked example

Adding an eleventh item to a ten-item list drops the oldest.

## Edge cases

The first activity creates a one-item history.

## Tests

See [mcp oauth](../../../../tests/feature/mcp_oauth_test.go) for the related workflow. Coverage of the exact example and boundary above has not been established.
