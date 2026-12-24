# MOD-17 · Change window bounds

[Register](../../README.md) · [Shared / models](../../backend.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Determine which records belong in an incremental sync.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[within](../../../../models/scopes.go#L55)

## Formula and rounding

Creation and update windows each use inclusive lower and upper bounds. Combine all supplied predicates. Unlike half-open expense months, adjacent windows sharing an instant may both include the same record.

## Expected calculation and worked example

A record created at noon matches a creation window from 11:00 through noon.

## Edge cases

Two inclusive windows can both return a record at the shared boundary.

## Tests

See [api inventory](../../../../tests/feature/api_inventory_test.go#L134) for the related workflow. Coverage of the exact example and boundary above has not been established.
