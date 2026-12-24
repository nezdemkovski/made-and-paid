# REP-67 · Current report period number

[Register](../../README.md) · [Reports](../../reports.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 24 December 2026

## Purpose

Choose the default period for a report using the company calendar, and assign ledger entries to the same quarter boundaries.

## Legal basis

This is a report navigation rule.

## Current implementation

[Company month](../../../../actions/reports.go#L342) · [CurrentPeriodNo](../../../../support/tax/reports/current_period.go) · [Quarter keys](../../../../support/tax/reports/periods.go#L67)

## Formula and rounding

For a calendar month m from 1 to 12, return m in monthly mode, floor((m + 2) / 3) in quarterly mode and 1 in annual mode. The quarterly calculation uses integer division.

## Expected calculation and worked example

March opens quarter 1. April opens quarter 2. In August, monthly mode opens period 8, quarterly mode opens period 3 and annual mode opens period 1.

## Edge cases

The company-local date can already be in the next month while the UTC date is in the previous one. Selecting a different report year alone keeps the default month. An explicit period number can override that default.

## Tests

[All month boundaries](../../../../support/tax/reports/current_period_test.go) · [Company-local month and explicit selection](../../../../tests/feature/reports_test.go)
