# ACT-18 · Bulk payment date

[Register](../../README.md) · [Shared / actions](../../actions.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Choose the posting day for each bulk payment.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[bulkPaidOn](../../../../actions/bulk.go#L108)

## Formula and rounding

Bulk payment uses the document due date when requested and available, otherwise an explicit payment date, otherwise today.

## Expected calculation and worked example

With due dates requested, a due date of May 10 wins over an explicit May 12 payment date.

## Edge cases

Missing both dates falls back to today.

## Tests

See [bulk](../../../../tests/feature/bulk_test.go) for the related workflow. Coverage of the exact example and boundary above has not been established.
