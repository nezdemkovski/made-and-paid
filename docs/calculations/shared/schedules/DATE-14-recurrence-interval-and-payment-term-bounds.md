# DATE-14 · Recurrence interval and payment term bounds

[Register](../../README.md) · [Shared / schedules](../../operations.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Check how far apart scheduled invoices and expenses can be and how long payment may take.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[generatorRules](../../../../actions/form_rules.go#L132), [expenseGeneratorRules](../../../../actions/form_rules.go#L149)

## Formula and rounding

The invoice generator accepts a supplied interval count from 1 to 1,000 and a due term from 0 to 365 days. Expense schedules accept counts from 1 to 999 and terms from 0 to 999 days. These checks operate on whole input values before any dates are generated.

## Expected calculation and worked example

An interval of 1,000 days and a 14-day term pass the invoice form bounds. The same interval exceeds the expense form limit by one.

## Edge cases

A 366-day term fits only the expense bounds. Zero days is a valid term but zero is outside both interval ranges.

## Tests

Related scenarios in [expense generators](../../../../tests/feature/expense_generators_test.go#L127), [generators](../../../../tests/feature/generators_test.go#L168). Exact boundary coverage has not been established.
