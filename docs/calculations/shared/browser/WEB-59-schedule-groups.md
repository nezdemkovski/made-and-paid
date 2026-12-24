# WEB-59 · Schedule groups

[Register](../../README.md) · [Shared / browser](../../frontend.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Separate active and inactive schedules from reusable templates.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[Index.tsx:96](../../../../resources/js/pages/ExpenseGenerators/Index.tsx#L96), [Index.tsx:43](../../../../resources/js/pages/Generators/Index.tsx#L43), [Index.tsx:57](../../../../resources/js/pages/Generators/Index.tsx#L57)

## Formula and rounding

Split expense schedules by active flag, count each group from its list. Invoice generators split by active state and optionally separate non-recurring templates.

## Expected calculation and worked example

Three expense schedules with flags true, false and true give two active and one inactive.

## Edge cases

Check an invoice list containing only non-recurring templates.

## Tests

Related workflow: [generators-list.spec.ts](../../../../tests/e2e/tests/generators-list.spec.ts). Coverage of the exact example and boundary above has not been established.
