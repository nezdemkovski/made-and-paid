# OPS-16 · Webhook listener timeout

[Register](../../README.md) · [Shared / operations](../../backend.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Allow time for a webhook HTTP request within its queue job.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[Listener](../../../../listeners/webhooks.go#L22), [delivery settings](../../../../support/webhooks/webhooks.go#L15)

## Formula and rounding

Webhook listener timeout = twice the 10-second HTTP timeout. Six tries use retry intervals of 1, 5, 30, 120 and 720 minutes.

## Expected calculation and worked example

A ten-second HTTP limit yields a twenty-second listener limit.

## Edge cases

A sixth attempt exhausts the configured retry budget.

## Tests

Related workflow: [webhooks_test.go](../../../../tests/feature/webhooks_test.go#L710). Coverage of the exact example and boundary above has not been established.
