# REP-38 · Estimate and expense tabs

[Register](../../README.md) · [Shared / reports](../../reports.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Summarize gross amounts and counts using each tab's date scope.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[EstimateSummaryOf](../../../../actions/summaries.go#L51), [ExpenseSummaryOf](../../../../actions/summaries.go#L70)

## Formula and rounding

Estimates and expenses count records and sum total_local. Without date filters, a 12-month lower bound applies to all, invoiced, expired and rejected estimates and to all and paid expenses. Draft estimates are counted separately across the company.

## Expected calculation and worked example

Two recent paid expenses of 120 and 80 give a paid count of two and total 200 in the absence of a date filter.

## Edge cases

Check a draft estimate older than the default window.

## Tests

See [expenses](../../../../tests/feature/expenses_test.go) for the related workflow. Coverage of the exact example and boundary above has not been established.
