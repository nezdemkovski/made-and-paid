# ACT-99 · Notification change batch size

[Register](../../README.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 24 December 2026 against the working tree

## Purpose

Keep a batch of notification changes within the available groups.

## Legal basis

The application sets these limits for this workflow. No statutory threshold applies to this product choice.

## Current implementation

[notifications.go](../../../../actions/notifications.go#L56)

## Formula and rounding

For a supplied changes list, require at least one entry and at most the number of defined notification groups. Check each group against the allowed values.

## Expected calculation and worked example

With N groups, a batch of N + 1 entries fails regardless of the requested email settings.

## Edge cases

An explicit empty list fails. Omitting the list uses the single-group form.

## Tests

[notifications_test.go](../../../../tests/feature/notifications_test.go)

These tests exercise related workflows. Direct coverage of each boundary has not been established.
