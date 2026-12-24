# REP-26 · Thirty-day cash-flow forecast

[Register](../../README.md) · [Shared / reports](../../reports.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 24 December 2026 against `c569ad6` · [Refactor review](../../reviews.md#financial-calculation-refactor--24-december-2026)

## Purpose

Separate expected inflows and outflows from amounts already overdue.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[CashflowForecastOf](../../../../actions/dashboard.go#L430), [CashflowOf](../../../../support/tax/reports/cashflow.go#L35)

## Formula and rounding

Forecast 30 days including today by due date. Customer debts are receipts, refunds and expenses are outflows. Expenses without due dates use issue date. The first three intervals span seven days each and the last spans nine. Exclude overdue amounts from totals. Net = receipts − outflows.

## Expected calculation and worked example

Within 30 days, a customer payment of 1,000 less a 100 refund and a 300 expense gives 600 net. A 200 overdue receivable stays outside the total.

## Edge cases

[Forecast interval boundaries](REP-66-cash-flow-forecast-intervals.md) covers the input boundaries.

Check day 29 and day 30 when today is day zero.

## Tests

See [dashboard](../../../../tests/feature/dashboard_test.go) for the related workflow. Coverage of the exact example and boundary above has not been established.
