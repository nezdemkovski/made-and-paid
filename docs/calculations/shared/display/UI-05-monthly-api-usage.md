# UI-05 · Monthly API usage

[Register](../../README.md) · [Shared / display](../../operations.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Track usage independently for each company and calendar month.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[CountAPIRequest](../../../../actions/api.go#L137)

## Formula and rounding

Count API requests by company and first day of the month. Missing current or previous months yield zero.

## Expected calculation and worked example

Three January requests and one February request give current 1 and previous 3 in February.

## Edge cases

Check January with no previous December record.

## Tests

Related workflow: [api_test.go](../../../../tests/feature/api_test.go#L221). Coverage of the exact example and boundary above has not been established.
