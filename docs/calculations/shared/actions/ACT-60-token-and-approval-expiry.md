# ACT-60 · Token and approval expiry

[Register](../../README.md) · [Shared / actions](../../actions.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 27 December 2026

## Purpose

Limit how long a request can be used.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[API token issuance](../../../../actions/api.go), [protected routes](../../../../routes/api.go) and [MCP approvals](../../../../actions/mcp_changes.go).

Laravel v0.7.0 sets the [token expiry](https://github.com/laravel/go-framework/blob/v0.7.0/auth/tokens.go#L128) and checks it in the [API guard](https://github.com/laravel/go-framework/blob/v0.7.0/auth/api.go#L115).

## Formula and rounding

Laravel adds two hours to the API token issue time and truncates the result to database precision. MCP approval requests expire ten minutes after creation. Both require an expiry strictly later than the current time.

## Expected calculation and worked example

At 09:00 issue an API token and create a review. They expire at 11:00 and 09:10 respectively.

## Edge cases

Equality with the expiry time is already expired.

## Tests

[API expiry and revocation](../../../../tests/feature/api_test.go) and [expired MCP approvals](../../../../tests/feature/mcp_writes_test.go).
