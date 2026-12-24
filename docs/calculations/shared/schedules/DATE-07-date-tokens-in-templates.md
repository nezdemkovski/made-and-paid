# DATE-07 · Date tokens in templates

[Register](../../README.md) · [Shared / schedules](../../operations.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Fill document text for the occurrence being issued.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[FillDateVariables](../../../../support/recurrence/recurrence.go#L62)

## Formula and rounding

Template variables d and m shift the date by days or months and extract the component. y adds the offset to the year. Only names change on line items.

## Expected calculation and worked example

On 31 December 2026, #d+1# gives 1 and #y+1# gives 2027.

## Edge cases

Check that a token in a line’s unit field stays unchanged.

## Tests

See [generators](../../../../tests/feature/generators_test.go) for the related workflow. Coverage of the exact example and boundary above has not been established.
