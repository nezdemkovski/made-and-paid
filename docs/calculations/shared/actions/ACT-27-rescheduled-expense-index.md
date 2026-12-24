# ACT-27 · Rescheduled expense index

[Register](../../README.md) · [Shared / actions](../../actions.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Prevent recreating an expense already generated on the new first date.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[expenseStartIndex](../../../../actions/expense_generators.go#L306)

## Formula and rounding

When rescheduling expenses, start at index one if the old schedule has occurred and its last generated date equals the new schedule’s first date. Otherwise start at zero. No next date forces inactive status.

## Expected calculation and worked example

If the last generated expense and the new first date are both May 1, continue at index 1.

## Edge cases

An exhausted schedule must become inactive.

## Tests

See [expense generators](../../../../tests/feature/expense_generators_test.go) for the related workflow. Coverage of the exact example and boundary above has not been established.
