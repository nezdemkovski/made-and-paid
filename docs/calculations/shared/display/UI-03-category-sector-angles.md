# UI-03 · Category sector angles

[Register](../../README.md) · [Shared / display](../../operations.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Allocate the full pie among positive values.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[PieChart](../../../../resources/js/features/reports/components/pie-chart.tsx#L20)

## Formula and rounding

Sector angle = 360° × value / sum of positive values. Exclude zero and negative slices.

## Expected calculation and worked example

Amounts 20, 60 and −5 give a positive total of 80 and sectors of 90° and 270°.

## Edge cases

Try a data set with no positive slices.

## Tests

Related workflow: [reports.spec.ts](../../../../tests/e2e/tests/reports.spec.ts). Coverage of the exact example and boundary above has not been established.
