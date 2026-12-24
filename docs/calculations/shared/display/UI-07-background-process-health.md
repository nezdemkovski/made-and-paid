# UI-07 · Background process health

[Register](../../README.md) · [Shared / display](../../operations.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Detect when scheduled work or queue processing has stalled.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[BackgroundProgressOf](../../../../actions/progress.go#L36)

## Formula and rounding

A missing heartbeat or an age of at least three minutes signals a stalled process. Check the scheduler before the worker.

## Expected calculation and worked example

At 12:00 a scheduler heartbeat at 11:57 is exactly three minutes old and marks the scheduler stalled.

## Edge cases

Check which warning wins when both heartbeats are missing.

## Tests

Related workflow: [progress_test.go](../../../../tests/feature/progress_test.go#L14). Coverage of the exact example and boundary above has not been established.
