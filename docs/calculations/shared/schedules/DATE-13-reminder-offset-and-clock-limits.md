# DATE-13 · Reminder offset and clock limits

[Register](../../README.md) · [Shared / schedules](../../operations.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Validate email automation settings before calculating the next send time.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[EmailSettingsForm](../../../../actions/email_settings.go#L57), [HalfHourPattern](../../../../support/emails/window.go#L13)

## Formula and rounding

Both due and overdue reminder offsets are integers from 0 to 60 days inclusive. Both sending times are required and must use two-digit hours from 00 to 23 and minutes of 00 or 30. The form rejects an invalid time without rounding it to a slot.

## Expected calculation and worked example

An offset of 60 days and window 08:30–17:00 pass these bounds. An offset of 61 or a start of 08:15 fails.

## Edge cases

Midnight is 00:00. The form rejects 24:00. These field checks alone impose no ordering between start and end.

## Tests

Related scenarios in [email settings](../../../../tests/feature/email_settings_test.go#L78). Exact boundary coverage has not been established.
