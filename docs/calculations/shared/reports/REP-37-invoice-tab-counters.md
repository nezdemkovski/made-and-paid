# REP-37 · Invoice tab counters

[Register](../../README.md) · [Shared / reports](../../reports.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Show counts and relevant balances for each invoice status.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[InvoiceTabsOf](../../../../actions/invoice_tabs.go#L27)

## Formula and rounding

Invoice tabs clear date filters. All, paid and cancelled tabs start at today minus 12 months. Sum total_local except for unpaid and overdue, which use remaining_local. Count separately per filter.

## Expected calculation and worked example

One recent invoice totaling 1,210 with 210 outstanding contributes one item and 1,210 to All but only 210 to Unpaid.

## Edge cases

Check an unpaid item older than 12 months and an active date filter.

## Tests

See [invoice tabs](../../../../tests/feature/invoice_tabs_test.go) for the related workflow. Coverage of the exact example and boundary above has not been established.
