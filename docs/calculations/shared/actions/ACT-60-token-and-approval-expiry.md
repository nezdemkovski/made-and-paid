# ACT-60 · Token and approval expiry

[Register](../../README.md) · [Shared / actions](../../actions.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Limit how long a request can be used.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[API token](../../../../actions/api.go#L101), [API lookup](../../../../actions/api.go#L122), [approval](../../../../actions/mcp_changes.go#L122), [expiry](../../../../actions/mcp_changes.go#L142)

## Formula and rounding

API tokens expire two hours after issue. MCP approval requests expire ten minutes after creation. Both require an expiry strictly later than now to remain valid.

## Expected calculation and worked example

At 09:00 issue an API token and create a review. They expire at 11:00 and 09:10 respectively.

## Edge cases

Equality with the expiry time is already expired.

## Tests

See [mcp writes](../../../../tests/feature/mcp_writes_test.go) for the related workflow. Coverage of the exact example and boundary above has not been established.
