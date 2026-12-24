# OPS-06 · MCP request timing

[Register](../../README.md) · [Shared / operations](../../backend.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Allow an approval wait for progress-enabled tool calls.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[Transport](../../../../mcpserver/server.go#L71), [waitForApproval](../../../../mcpserver/write.go#L113)

## Formula and rounding

The MCP handler permits 16 concurrent requests and a 32 KiB request body. A tool call with a progress token gets 10 + 90 seconds instead of 10. Approval checks run every 500 ms until cancellation, readiness or the 90-second timer. A timer expiry invokes the change handler, which must still evaluate approval.

## Expected calculation and worked example

A qualifying call has a 10 + 90 = 100 second timeout.

## Edge cases

A request without a progress token receives the standard ten seconds.

## Tests

Related scenarios: [tests](../../../../tests/feature/mcp_transport_test.go).
