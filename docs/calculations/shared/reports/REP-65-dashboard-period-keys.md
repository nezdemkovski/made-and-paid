# REP-65 · Dashboard period keys

[Register](../../README.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 24 December 2026

## Purpose

Use the same reporting window for the ledger query and the chart, including empty periods.

## Legal basis

The chart horizon is a product choice.

## Current implementation

[DashboardPeriods](../../../../support/tax/reports/dashboard_periods.go), [Period keys](../../../../support/tax/reports/periods.go), [Chart selection](../../../../actions/dashboard.go)

## Formula and rounding

For position i from 0 through 5, use the first day of the current month minus (5 − i) × step calendar months. The step is 1, 3 or 12 for months, quarters or years. Format each result at the requested granularity.

## Expected calculation and worked example

In January 2026 the monthly series runs from 2025-08 to 2026-01. The quarterly series starts at 2024-Q4 and ends at 2026-Q1. The yearly series starts at 2021.

## Edge cases

The current period is included even on its first day. Using day one avoids skipping February when today is the 31st.

## Tests

[Year transitions](../../../../support/tax/reports/dashboard_periods_test.go), [Ledger reuse](../../../../tests/feature/dashboard_queries_test.go)
