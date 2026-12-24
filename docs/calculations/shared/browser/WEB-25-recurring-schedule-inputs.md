# WEB-25 · Recurring schedule inputs

[Register](../../README.md) · [Shared / browser](../../frontend.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Keep schedule intervals positive and date bounds ordered.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[recurring-expense-form.tsx:221](../../../../resources/js/features/expenses/components/recurring-expense-form.tsx#L221), [recurring-expense-form.tsx:264](../../../../resources/js/features/expenses/components/recurring-expense-form.tsx#L264), [generator-editor.tsx:185](../../../../resources/js/features/templates/components/generator-editor.tsx#L185), [recurring-period.ts:4](../../../../resources/js/features/expenses/lib/recurring-period.ts#L4)

## Formula and rounding

Clamp custom recurrence counts to at least one. Expense schedules constrain start to today or later and end to start or later. Labels recognize 7 or 14 days and 1, 3, 6 or 12 months.

## Expected calculation and worked example

A custom interval of 0 becomes 1. With start 12 May, the earliest end date is 12 May.

## Edge cases

Try an end date earlier than the start.

## Tests

Related workflow: [recurring.spec.ts](../../../../tests/e2e/tests/recurring.spec.ts). Coverage of the exact example and boundary above has not been established.
