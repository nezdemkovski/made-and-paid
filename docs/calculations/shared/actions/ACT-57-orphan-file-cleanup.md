# ACT-57 · Orphan file cleanup

[Register](../../README.md) · [Shared / actions](../../actions.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Delete unused uploads only after the grace period.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[PurgeOrphanFiles](../../../../actions/files.go#L233)

## Formula and rounding

Purge unattached files strictly older than 24 hours when outside the inbox and unreferenced by appearances, invoice branding or exports. Count deleted files across successful batches.

## Expected calculation and worked example

A 25-hour-old unattached file outside the inbox with no references qualifies.

## Edge cases

An export reference prevents deletion.

## Tests

See [files](../../../../tests/feature/files_test.go#L287) for the related workflow. Coverage of the exact example and boundary above has not been established.
