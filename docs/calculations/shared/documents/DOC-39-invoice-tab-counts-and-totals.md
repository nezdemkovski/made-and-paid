# DOC-39 · Invoice tab counts and totals

[Register](../../README.md) · [Shared / documents](../../documents.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Show each tab’s own amount and time horizon.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[InvoiceTabsOf](../../../../actions/invoice_tabs.go#L27)

## Formula and rounding

Tabs count and sum after clearing period filters. All, paid and cancelled tabs start 12 months before today. Unpaid and overdue tabs sum local remaining. Other tabs sum local totals. Empty sums return zero.

## Expected calculation and worked example

Two open recent invoices totaling 100 and 80 with 20 and 30 remaining give an unpaid count of 2 and sum of 50.

## Edge cases

Check that older unpaid invoices remain visible outside the all-tab window.

## Tests

Related scenarios: [test](../../../../tests/feature/invoice_tabs_test.go#L8).
