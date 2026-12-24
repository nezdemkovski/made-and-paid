# MOD-21 · Email sending time options

[Register](../../README.md) · [Shared / models](../../backend.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Offer a half-hour time grid.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[sendingTimes](../../../../handlers/emailsettings/emailsettings.go#L54)

## Formula and rounding

Sending time options enumerate 24 hours × 2 slots in ascending order, from 00:00 through 23:30. This list contains 48 wall-clock labels even on a clock-change day.

## Expected calculation and worked example

Two labels for each of 24 hours yield 48 choices ending at 23:30.

## Edge cases

Clock changes do not add or remove labels.

## Tests

Related workflow: [email_settings_test.go](../../../../tests/feature/email_settings_test.go). Coverage of the exact example and boundary above has not been established.
