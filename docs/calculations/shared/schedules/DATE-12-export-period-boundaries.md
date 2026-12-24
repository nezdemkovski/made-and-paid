# DATE-12 · Export period boundaries

[Register](../../README.md) · [Shared / schedules](../../operations.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Select the intended calendar interval for exported documents.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[exportRange](../../../../actions/exports.go#L137)

## Formula and rounding

Exports default to last month. Quarter q starts in month 3 × (q − 1) + 1. Include the end date. Open custom bounds default to 1900-01-01 and 2999-12-31.

## Expected calculation and worked example

Quarter 3 of 2026 starts in month 7 and includes 1 July through 30 September.

## Edge cases

Check a January default export and a custom range with no upper bound.

## Tests

See [export selection](../../../../tests/feature/export_selection_test.go) for the related workflow. Coverage of the exact example and boundary above has not been established.
