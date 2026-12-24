# ACT-53 · Webhook retry time

[Register](../../README.md) · [Shared / actions](../../actions.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Schedule the next attempt after a failed delivery.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[delivery](../../../../actions/webhooks.go#L366), [backoff](../../../../support/webhooks/webhooks.go#L21), [requeue](../../../../actions/webhooks.go#L190)

## Formula and rounding

Increment attempts for each webhook delivery claim. On retriable failure set next attempt to now plus the delay in [SUP-26](../services/SUP-26-webhook-retry-delay.md). Stop after six. Manual requeue resets attempts to zero and schedules now.

## Expected calculation and worked example

A retriable first attempt at 14:00 schedules a retry at 14:01.

## Edge cases

The sixth failure ends automatic retries.

## Tests

See [webhooks](../../../../tests/feature/webhooks_test.go) for the related workflow. Coverage of the exact example and boundary above has not been established.
