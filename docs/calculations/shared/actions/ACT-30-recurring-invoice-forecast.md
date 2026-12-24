# ACT-30 · Recurring invoice forecast

[Register](../../README.md) · [Shared / actions](../../actions.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Distinguish active schedule count from expected monetary volume.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[RecurringInvoiceStatsOf](../../../../actions/generators.go#L267)

## Formula and rounding

Recurring invoice statistics count active recurring schedules including those without a next date. For each [DATE-06](../schedules/DATE-06-overlapping-forecast-windows.md) window, count dated occurrences and multiply each schedule’s local subtotal and total by its occurrence count. The monthly response exposes only the net amount and month. Round the aggregate at local currency precision using [REP-28](../reports/REP-28-recurring-plan-totals.md).

## Expected calculation and worked example

Two active schedules, one undated and one with three occurrences of 100 net and 121 total, give two active schedules. A window containing all three occurrences has count 3, net 300 and gross 363.

## Edge cases

An undated schedule contributes no amounts.

## Tests

See [generators](../../../../tests/feature/generators_test.go) for the related workflow. Coverage of the exact example and boundary above has not been established.
