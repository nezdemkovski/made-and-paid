# OPS-12 · Daily background jobs

[Register](../../README.md) · [Shared / operations](../../backend.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Separate daily cleanup from weekday registry refreshes.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[Schedule](../../../../commands/schedule.go#L19), [refresh](../../../../jobs/refresh_ares.go#L19)

## Formula and rounding

Purge orphan files, exports, webhook deliveries, autosaved drafts and trash daily. Refresh ARES on weekdays at 01:30 with a 12-hour job uniqueness window.

## Expected calculation and worked example

A normal Monday has one ARES refresh slot at 01:30.

## Edge cases

Saturday has no scheduled ARES refresh.

## Tests

See [exports](../../../../tests/feature/exports_test.go#L438) for the related workflow. Coverage of the exact example and boundary above has not been established.
