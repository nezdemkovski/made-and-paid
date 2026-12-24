# OPS-15 · Storage deletion recovery

[Register](../../README.md) · [Shared / operations](../../backend.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Retry failed storage deletions without processing a locked path twice.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[Pending deletion](../../../../jobs/cleanup/pending.go#L35), [sweep](../../../../jobs/cleanup/pending.go#L58), [job](../../../../jobs/cleanup/delete.go#L20)

## Formula and rounding

Pending storage deletion sets retry time to now + five minutes. Each sweep processes up to 100 entries ordered by retry time then path, skipping locked rows. Delete jobs allow six tries with waits of 1, 5, 30, 60 and 360 minutes.

## Expected calculation and worked example

A sweep with 101 eligible unlocked paths can handle at most 100.

## Edge cases

A path locked by another worker is skipped.

## Tests

Related workflow: [files_test.go](../../../../tests/feature/files_test.go#L512). Coverage of the exact example and boundary above has not been established.
