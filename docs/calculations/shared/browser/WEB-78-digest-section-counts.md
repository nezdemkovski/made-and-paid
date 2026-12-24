# WEB-78 · Digest section counts

[Register](../../README.md) · [Shared / browser](../../frontend.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Show how many messages each digest group contains.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[notification-digest.txt:5](../../../../resources/views/mails/notification-digest.txt#L5)

## Formula and rounding

Notification digest section counts equal the length of each section’s line array.

## Expected calculation and worked example

A section with three lines displays a count of 3.

## Edge cases

Check a group with no lines.

## Tests

Related workflow: [notifications_test.go](../../../../tests/feature/notifications_test.go). Coverage of the exact example and boundary above has not been established.
