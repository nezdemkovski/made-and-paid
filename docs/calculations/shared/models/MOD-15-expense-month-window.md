# MOD-15 · Expense month window

[Register](../../README.md) · [Shared / models](../../backend.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Select expenses issued within the chosen calendar month.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[ExpensesIn](../../../../models/expense.go#L186), [InMonth](../../../../models/expense.go#L232), [monthOf](../../../../handlers/expenses/expenses.go#L219)

## Formula and rounding

This and last month use issued expenses with issue date ≥ first day and < next month. The list shows the day before the exclusive end and provides previous and next YYYY-MM keys. December rolls to January of the next year.

## Expected calculation and worked example

February 2024 includes February 29 and excludes March 1.

## Edge cases

January's previous month belongs to the prior year.

## Tests

Related scenarios: [expense tests](../../../../tests/feature/expenses_test.go).
