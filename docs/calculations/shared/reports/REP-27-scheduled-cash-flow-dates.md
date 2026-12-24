# REP-27 · Scheduled cash-flow dates

[Register](../../README.md) · [Shared / reports](../../reports.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Track upcoming document issues separately from when cash is expected.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[CashflowForecastOf](../../../../actions/dashboard.go#L430)

## Formula and rounding

Count active scheduled issues within the horizon through the schedule end. Cash enters on issue date plus terms, so counts can include payments beyond the horizon. Income uses total_local. Expenses use the rounded product of total and exchange rate.

## Expected calculation and worked example

With a window from 1 to 30 June, an active invoice scheduled for 28 June with seven-day terms counts once but its 5 July receipt adds zero to June.

## Edge cases

Check an issue falling exactly on the schedule end.

## Tests

See [dashboard](../../../../tests/feature/dashboard_test.go) for the related workflow. Coverage of the exact example and boundary above has not been established.
