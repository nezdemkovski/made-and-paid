# ACT-15 · Bulk tag replacement

[Register](../../README.md) · [Shared / actions](../../actions.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Apply removals and additions consistently across selected records.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[mergeTags](../../../../actions/bulk.go#L108)

## Formula and rounding

Bulk tag edits first remove case-insensitive matches, then append trimmed, nonempty additions missing from the surviving list, ignoring case. Adding and removing the same name leaves it present.

## Expected calculation and worked example

Remove Blue from Blue and Red, then add blue twice. The result is Red and one blue.

## Edge cases

A whitespace-only addition has no effect.

## Tests

See [bulk](../../../../tests/feature/bulk_test.go) for the related workflow. Coverage of the exact example and boundary above has not been established.
