# REP-36 · Contact section totals

[Register](../../README.md) · [Shared / reports](../../reports.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 24 December 2026 against the working tree

## Purpose

Keep full qualifying totals visible above shortened lists.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[ContactInvoiceSectionOf](../../../../actions/contact_details.go#L165), [ContactExpenseSectionOf](../../../../actions/contact_details.go#L213)

## Formula and rounding

Contact sections calculate before limiting results. Unpaid invoices sum nonnegative remaining_local after payments, including VAT. Negative outstanding balances appear separately as refunds with the sign reversed for display. Both sections exclude payment tax documents. Paid invoices sum subtotal_local excluding tax documents. Paid invoices also exclude pro formas already invoiced. All expenses sum total_local. Open expenses sum remaining_local after payments.

## Expected calculation and worked example

An invoice of 1,000 with 900 paid shows 100 outstanding. A separate open correction of −30 shows 30 to refund. A supplier bill of 400 with 150 paid shows 250 outstanding.

## Edge cases

Check a paid pro forma already replaced by a final invoice.

## Tests

[Partial supplier payments and customer refunds remain separate from gross invoice balances](../../../../tests/feature/contact_details_test.go#L65).

See [contact overview](../../../../tests/feature/contact_overview_test.go) for the related workflow.
