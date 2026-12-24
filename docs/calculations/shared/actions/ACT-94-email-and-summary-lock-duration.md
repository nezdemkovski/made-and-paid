# ACT-94 · Email and summary lock duration

[Register](../../README.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 24 December 2026 against the working tree

## Purpose

Avoid concurrent delivery work under the same key.

## Legal basis

The application sets these limits for this workflow. No statutory threshold applies to this product choice.

## Current implementation

[emails.go](../../../../actions/emails.go#L209) · [notifications.go](../../../../actions/notifications.go#L154)

## Formula and rounding

Acquire a database-backed lock with a five-minute lease for an email ID or summary key. Five minutes equals 300 seconds.

## Expected calculation and worked example

A lease acquired at 10:00 expires at 10:05 if held without early release or renewal.

## Edge cases

Different keys do not share the lease. Expiry alone cannot establish that delivery succeeded.

## Tests

[emails_test.go](../../../../tests/feature/emails_test.go) · [notifications_test.go](../../../../tests/feature/notifications_test.go)

These tests exercise related workflows. Direct coverage of each boundary has not been established.
