# ACT-31 · Recurring expense forecast

[Register](../../README.md) · [Shared / actions](../../actions.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Report projected cost before tax.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[RecurringExpenseStatsOf](../../../../actions/expense_generators.go#L215), [occurrencesUntil](../../../../actions/recurring.go#L106)

## Formula and rounding

Expense statistics count all active schedules. For those with a next date, sum local bases across VAT rows and multiply by occurrence count per [DATE-06](../schedules/DATE-06-overlapping-forecast-windows.md) window. Expose net only. Both statistics start at the stored next date, with no separate lower bound of today.

## Expected calculation and worked example

Bases 30 and 70 repeated twice give 200 net.

## Edge cases

A stored next date before today can enter the window.

## Tests

See [expense generators](../../../../tests/feature/expense_generators_test.go) for the related workflow. Coverage of the exact example and boundary above has not been established.
