# UI-04 · Readable axis steps

[Register](../../README.md) · [Shared / display](../../operations.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Select a four-step upper bound that covers the data.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[income](../../../../resources/js/components/common/income-chart.tsx#L35), [plan](../../../../resources/js/features/reports/components/plan-chart.tsx#L13)

## Formula and rounding

Round the upper axis bound up to four steps selected from 0.25, 0.5, 1, 2, 2.5, 5 or 10 times a power of ten.

## Expected calculation and worked example

For a maximum of 380, the first qualifying step is 100, giving an upper bound of 400.

## Edge cases

Check a maximum exactly equal to a candidate bound.

## Tests

Related workflow: [dashboard.spec.ts](../../../../tests/e2e/tests/dashboard.spec.ts). Coverage of the exact example and boundary above has not been established.
