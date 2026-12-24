# ACT-54 · Automatic email retries

[Register](../../README.md) · [Shared / actions](../../actions.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Distinguish initial scheduling from retry delays.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[schedule](../../../../actions/emails.go#L261), [recordEmailAttempt](../../../../actions/emails.go#L523), [Retries](../../../../support/emails/retries.go#L7)

## Formula and rounding

Store the [SUP-24](../services/SUP-24-local-email-sending-window.md) send time when delivery is deferred or that time lies in the future. Increment the attempt count before looking up [SUP-25](../services/SUP-25-email-retry-delay.md). Only automatic mail with a remaining retry sets a new scheduled time to now plus that delay.

## Expected calculation and worked example

An automatic first failure at 10:00 schedules 10:05.

## Edge cases

A manual message does not use this retry calculation.

## Tests

See [email retries](../../../../tests/feature/email_retries_test.go) for the related workflow. Coverage of the exact example and boundary above has not been established.
