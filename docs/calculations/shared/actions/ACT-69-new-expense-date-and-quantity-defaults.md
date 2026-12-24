# ACT-69 · New expense date and quantity defaults

[Register](../../README.md) · [Shared / actions](../../actions.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Prepare a new expense before applying imported values.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[ExpensePrefillOf](../../../../actions/expense_prefills.go#L74)

## Formula and rounding

Set issue, receipt and taxable fulfilment dates to company today. Add the configured number of calendar days for the suggested due date. Start one line at quantity one with the configured default VAT rate. Selecting a contact at this stage sets the contact ID without recalculating the term.

## Expected calculation and worked example

On 28 February 2028 with a two-day default, the three initial dates are 28 February and the due date is 1 March. The initial line has quantity 1.

## Edge cases

A duplicate starts from the source expense instead. Inbox data can subsequently replace suggested values.

## Tests

Related scenarios in [expenses](../../../../tests/feature/expenses_test.go#L239). Exact boundary coverage has not been established.
