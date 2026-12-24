# ACT-35 · Digest eligibility

[Register](../../README.md) · [Shared / actions](../../actions.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Send at most one scheduled digest per eligible local day.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[SendNotificationDigests](../../../../actions/notifications.go#L125), [sendPendingDigest](../../../../actions/notifications.go#L166)

## Formula and rounding

An accepted member with selected email groups becomes eligible at 07:00 local time if not processed today. An explicit date bypasses the hour check. Empty digests still mark the day processed. Count only successful nonempty sends.

## Expected calculation and worked example

An eligible member at 06:59 waits. At 07:00 an empty digest marks the day processed with zero sends.

## Edge cases

An explicit day bypasses the hour check.

## Tests

See [notifications](../../../../tests/feature/notifications_test.go) for the related workflow. Coverage of the exact example and boundary above has not been established.
