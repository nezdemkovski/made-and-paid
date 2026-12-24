# OPS-29 · Personal event page size

[Register](../../README.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 24 December 2026 against `8e85d69`

## Purpose

Page the signed-in user’s security history separately from company events.

## Legal basis

This is an application limit.

## Current implementation

[events.go](../../../../identity/events.go)

## Formula and rounding

Filter by user before pagination. Sort newest first, breaking ties by descending ID. Use ten entries per page and redirect a request beyond the last page to that page.

## Expected calculation and worked example

With 25 entries the three pages contain 10, 10 and 5 events. Page four redirects to page three.

## Edge cases

An event belonging to another user cannot change the count or offset.

## Tests

[user_events_test.go](../../../../tests/feature/user_events_test.go)

TestUserEventsArePaginatedNewestFirst covers the 25-entry example and user isolation.
