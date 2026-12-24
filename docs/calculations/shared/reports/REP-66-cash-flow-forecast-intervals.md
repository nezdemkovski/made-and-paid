# REP-66 · Cash flow forecast intervals

[Register](../../README.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 24 December 2026

## Purpose

Build a single calendar window for scheduled items and due-date totals.

## Legal basis

The forecast horizon and grouping are product choices.

## Current implementation

[ForecastWindow](../../../../support/tax/reports/forecast_window.go), [CashflowOf](../../../../support/tax/reports/cashflow.go), [Dashboard forecast](../../../../actions/dashboard.go)

## Formula and rounding

Take today as day zero. End on day 29 inclusive. Start four spans at offsets 0, 7, 14 and 21. The first three end six days after their start. Extend the fourth through day 29, so it contains nine days.

## Expected calculation and worked example

Starting on 8 February 2024 produces 8–14 February, 15–21 February, 22–28 February and 29 February–8 March. A payment due on 9 March falls outside the forecast.

## Edge cases

Calendar addition includes leap days. Earlier due dates appear separately as overdue. [REP-27](REP-27-scheduled-cash-flow-dates.md) explains why scheduled issue counts can include later payments.

## Tests

[Leap day and last interval](../../../../support/tax/reports/forecast_window_test.go), [Weekly totals](../../../../support/tax/reports/cashflow_test.go), [Dashboard dates](../../../../tests/feature/dashboard_test.go)
