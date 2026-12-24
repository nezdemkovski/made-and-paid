# OPS-09 · Session time windows

[Register](../../README.md) · [Shared / operations](../../backend.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Select active sessions and recent confirmations.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[Sessions](../../../../identity/sessions.go#L45), [windows](../../../../identity/identity.go#L16), [within](../../../../identity/confirm.go#L134), [cookie](../../../../models/account.go#L235), [session storage](../../../../bootstrap/sessions.go#L21)

## Formula and rounding

Include sessions with last activity at or after now minus configured lifetime. Confirmation and pending login windows are 15 and 5 minutes. The shared elapsed-time check accepts equality. The account selection cookie lifetime is 400 × 24 hours.

## Expected calculation and worked example

A confirmation at noon satisfies a 15-minute window at 12:15.

## Edge cases

After 12:15 the same confirmation expires.

## Tests

Related scenarios: [test](../../../../tests/feature/sessions_test.go#L84).
