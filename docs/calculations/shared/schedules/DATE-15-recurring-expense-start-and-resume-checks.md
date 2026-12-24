# DATE-15 · Recurring expense start and resume checks

[Register](../../README.md) · [Shared / schedules](../../operations.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Decide whether an expense schedule can retain a past start date after an edit.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[StoreExpenseGenerator](../../../../actions/expense_generators.go#L124), [updateExpenseGenerator](../../../../actions/expense_generators.go#L150), [schedule](../../../../actions/expense_generators.go#L299)

## Formula and rounding

Creating a schedule requires start ≥ company today. On edit, repeat this check if the start, interval unit, interval count or last-day flag changes. When rescheduling, start at index one if the most recent prior occurrence matches the new first date, or zero otherwise. Without rescheduling, retain the occurrence count. A transition from inactive to active additionally rejects a calculated next date before today.

## Expected calculation and worked example

On 10 June, a monthly schedule starting 1 May with next date 1 July may keep its start when its name changes. Changing its interval while retaining 1 May fails the start check.

## Edge cases

A next date equal to today passes. Changing only the end date does not itself reset the occurrence index.

## Tests

Related scenarios in [expense generators](../../../../tests/feature/expense_generators_test.go#L147). Exact boundary coverage has not been established.
