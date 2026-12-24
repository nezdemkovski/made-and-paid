# ACT-58 · Export expiry

[Register](../../README.md) · [Shared / actions](../../actions.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Retire stalled jobs and remove old output files.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[history](../../../../actions/exports.go#L840), [PurgeExports](../../../../actions/exports.go#L848)

## Formula and rounding

Fail pending exports at age 24 hours or more. History includes exports up to 90 × 24 hours old. Purge older files and fileless rows, returning the file count only.

## Expected calculation and worked example

A pending export aged 24 hours fails. A 91-day-old completed file is eligible for purge.

## Edge cases

Deleting a fileless row adds zero to the file count.

## Tests

[Export retention](../../../../tests/feature/exports_test.go#L428) checks history visibility, deletion of expired records and removal of the stored file. The exact equality cases follow the query predicates.
