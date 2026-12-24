# SUP-57 · Cash flow interval rounding

[Register](../../README.md) · [Shared / services](../../support.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 24 December 2026 against `c569ad6` · [Refactor review](../../reviews.md#financial-calculation-refactor--24-december-2026)

## Purpose

Reconcile forecast totals with rounded interval values.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[cashflow.go](../../../../support/tax/reports/cashflow.go#L35)

## Formula and rounding

Cashflow rounds incoming and outgoing sums per inclusive interval before subtracting. Totals sum those rounded interval amounts. The separate overdue bucket considers only dates strictly before the start.

## Expected calculation and worked example

Two intervals each containing 10.005 incoming and zero outgoing yield 10.01 each and 20.02 combined in a two-place currency.

## Edge cases

Check that an item one day before the first interval appears only in overdue.

## Tests

Related scenarios: [test](../../../../support/tax/reports/cashflow_test.go#L5).
