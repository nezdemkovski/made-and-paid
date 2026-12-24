# REP-36 · Contact section totals

[Register](../../README.md) · [Shared / reports](../../reports.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Keep full qualifying totals visible above shortened lists.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[ContactInvoiceSectionOf](../../../../actions/contact_details.go#L165), [ContactExpenseSectionOf](../../../../actions/contact_details.go#L213)

## Formula and rounding

Contact sections calculate before limiting results. Unpaid and paid invoices sum subtotal_local excluding tax documents. Paid invoices also exclude pro formas already invoiced. Expenses sum total_local across all or only open records.

## Expected calculation and worked example

Three unpaid ordinary invoices of 100, 200 and 300 net give 600 total even when the preview shows only two.

## Edge cases

Check a paid pro forma already replaced by a final invoice.

## Tests

See [contact overview](../../../../tests/feature/contact_overview_test.go) for the related workflow. Coverage of the exact example and boundary above has not been established.
