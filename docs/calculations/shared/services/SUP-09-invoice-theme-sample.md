# SUP-09 · Invoice theme sample

[Register](../../README.md) · [Shared / services](../../support.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Show a predictable example when choosing a print design.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[samples.go](../../../../support/documents/samples.go#L14)

## Formula and rounding

The theme sample uses today, a due date 14 days later and the current year with suffix 0018. It displays fixed values 1,250, 500 and 250 with total and balance both fixed at 2,000.

## Expected calculation and worked example

On 20 December 2026 the sample shows 2026-0018, a due date of 3 January 2027 and 2,000 due.

## Edge cases

Check that crossing New Year does not change the issue-year prefix.

## Tests

Related workflow: [appearance_test.go](../../../../tests/feature/appearance_test.go). Coverage of the exact example and boundary above has not been established.
