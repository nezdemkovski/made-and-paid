# OPS-36 · Session list page size

[Register](../../README.md) · [Request and storage limits](../../backend.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 24 December 2026

## Purpose

Keep the current browser visible without consuming a slot in the other-device list.

## Legal basis

This is an application rule.

## Current implementation

[sessions.go](../../../../identity/sessions.go)

## Formula and rounding

Apply the [activity cutoff](OPS-09-session-time-windows.md) and user filter first. Fetch the current session separately. Sort the rest by descending last activity, then descending ID, and return six per page.

## Expected calculation and worked example

With the current browser and seven other active devices, the paginated list has six entries on page one and one on page two. The current browser is separate on both pages.

## Edge cases

A missing current row leaves the separate slot empty. When a requested page exceeds the last page, redirect to the last available one.

## Tests

[sessions_test.go](../../../../tests/feature/sessions_test.go)

TestSessionPagesPinTheCurrentBrowserAndKeepOtherDevicesSeparate and the expiration test exercise these boundaries.
