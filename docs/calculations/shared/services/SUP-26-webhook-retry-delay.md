# SUP-26 · Webhook retry delay

[Register](../../README.md) · [Shared / services](../../support.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Space repeated delivery attempts according to the retry schedule.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[webhooks.go](../../../../support/webhooks/webhooks.go#L15), [webhooks.go](../../../../support/webhooks/webhooks.go#L49)

## Formula and rounding

Webhook backoff after positive attempt n selects entry min(n, 5) from 1 minute, 5 minutes, 30 minutes, 2 hours and 12 hours. The application defines six attempts and a ten-second request timeout.

## Expected calculation and worked example

A fourth failed attempt at 14:00 has a two-hour delay, giving 16:00.

## Edge cases

Check that a fifth failure waits 12 hours and the caller stops after six attempts.

## Tests

Related scenarios: [test](../../../../support/webhooks/webhooks_test.go#L37).
