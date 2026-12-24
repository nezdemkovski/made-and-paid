# SUP-25 · Email retry delay

[Register](../../README.md) · [Shared / services](../../support.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Limit automatic retries after unsuccessful email attempts.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[retries.go](../../../../support/emails/retries.go#L5)

## Formula and rounding

After email attempt one wait five minutes. After attempt two wait 30 minutes. Any other input gives zero duration and no retry.

## Expected calculation and worked example

A first failed attempt at 10:00 retries at 10:05. If that attempt fails immediately, the next is at 10:35.

## Edge cases

Check that attempt three schedules no further retry.

## Tests

Related workflow: [email_retries_test.go](../../../../tests/feature/email_retries_test.go#L60). Coverage of the exact example and boundary above has not been established.
