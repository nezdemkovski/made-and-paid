# ACT-14 · Bulk selection cardinality

[Register](../../README.md) · [Shared / actions](../../actions.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Avoid applying a bulk operation twice to the same record.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[BulkForm](../../../../actions/bulk.go#L51), [record](../../../../actions/bulk.go#L71), [distinctIDs](../../../../actions/bulk.go#L118)

## Formula and rounding

Bulk requests accept 1–500 IDs before deduplication. Process each distinct ID once in first-seen order. Successful IDs enter done, API refusals enter skipped, other errors interrupt processing.

## Expected calculation and worked example

IDs 8, 3, 8 process 8 then 3 once each.

## Edge cases

501 identical input IDs exceed the limit before deduplication.

## Tests

See [bulk](../../../../tests/feature/bulk_test.go) for the related workflow. Coverage of the exact example and boundary above has not been established.
