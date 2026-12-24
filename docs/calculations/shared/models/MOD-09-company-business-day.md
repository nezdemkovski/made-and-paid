# MOD-09 · Company business day

[Register](../../README.md) · [Shared / models](../../backend.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Use the company's local calendar for date-sensitive results.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[AccountLocation](../../../../models/account.go#L98), [Today](../../../../models/account.go#L110)

## Formula and rounding

Today is the calendar day in the account location from context, falling back to UTC only if no location was set. Date-based statuses can change before or after UTC midnight.

## Expected calculation and worked example

At 23:30 UTC on January 1, Prague is already on January 2.

## Edge cases

A missing account location falls back to UTC.

## Tests

Related scenarios: [account midnight](../../../../tests/feature/account_time_zone_test.go#L34).
