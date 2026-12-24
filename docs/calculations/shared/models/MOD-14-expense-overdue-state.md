# MOD-14 · Expense overdue state

[Register](../../README.md) · [Shared / models](../../backend.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Classify expenses by their current unpaid deadline.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[Expense.DisplayStatus](../../../../models/expense.go#L157), [status filters](../../../../models/expense.go#L207), [scope](../../../../models/scopes.go#L20)

## Formula and rounding

Paid expenses take precedence over overdue. An open expense is overdue strictly after a non-null due date. A missing due date stays open. An issued expense can have a payment undone when paid or when its paid amount is positive.

## Expected calculation and worked example

On April 5 an open expense due April 4 is overdue.

## Edge cases

A paid expense remains paid after its due date.

## Tests

Related workflow: [expenses_test.go](../../../../tests/feature/expenses_test.go). Coverage of the exact example and boundary above has not been established.
