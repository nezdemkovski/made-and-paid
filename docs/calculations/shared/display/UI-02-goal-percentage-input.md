# UI-02 · Goal percentage input

[Register](../../README.md) · [Shared / display](../../operations.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Convert adjustment percentages to whole numbers before requesting a plan.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[editor](../../../../resources/js/features/reports/components/goals-editor.tsx#L60)

## Formula and rounding

Truncate income and expense goal percentages toward zero. Empty or nonnumeric input becomes zero.

## Expected calculation and worked example

Income 12.9 and expenses −4.8 produce 12 and −4.

## Edge cases

Try empty and nonnumeric input.

## Tests

Related workflow: [reports.spec.ts](../../../../tests/e2e/tests/reports.spec.ts). Coverage of the exact example and boundary above has not been established.
