# ACT-68 · MCP delivery timing preview

[Register](../../README.md) · [Shared / actions](../../actions.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Distinguish future scheduled mail from mail eligible for the next delivery run.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[MCPMailPreview](../../../../actions/mcp_delivery.go#L204)

## Formula and rounding

Start with next_delivery true. Only a nonempty scheduled time strictly later than the current instant sets next_delivery to false and exposes scheduled_for. This comparison uses the computed schedule without rounding the current time.

## Expected calculation and worked example

At 09:00, a computed schedule of 09:30 is shown as a future delivery. At exactly 09:30 the same timestamp qualifies for the next delivery run.

## Edge cases

A missing or past timestamp leaves scheduled_for absent. Eligibility does not guarantee delivery.

## Tests

Related scenarios in [mcp writes](../../../../tests/feature/mcp_writes_test.go#L98). Exact boundary coverage has not been established.
