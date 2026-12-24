# DATE-11 · List period boundaries

[Register](../../README.md) · [Shared / schedules](../../operations.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Include every day in the chosen period exactly once.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[Range](../../../../models/list_period.go#L18)

## Formula and rounding

List periods run from the start of a month, quarter or year to the exclusive next boundary. Display the last included date.

## Expected calculation and worked example

Quarter 2 of 2026 includes 1 April through 30 June and excludes 1 July.

## Edge cases

Check a leap-year February and an invoice on 29 February.

## Tests

See [invoice filters](../../../../tests/feature/invoice_filters_test.go) for the related workflow. Coverage of the exact example and boundary above has not been established.
