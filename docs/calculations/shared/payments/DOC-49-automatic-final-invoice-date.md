# DOC-49 · Automatic final invoice date

[Register](../../README.md) · [Shared / payments](../../documents.md)

**Verification status** Verified

**Last verified** 24 December 2026 for the stated scope

**Code reviewed** 24 December 2026

## Purpose

Set the dates of a final invoice created when a proforma is marked paid.

## Legal basis

**Scope** Czech transactions, December 2026

[Czech VAT Act § 21(1)](https://www.zakonyprolidi.cz/cs/2004-235#p21) generally sets the tax point for ordinary goods at delivery. [§ 20a](https://www.zakonyprolidi.cz/cs/2004-235#p20a) separately addresses a qualifying advance. The paid-final path can now use an explicitly recorded earlier delivery date. A later delivery after a qualifying advance needs a separate final invoice and advance review.

## Current implementation

[invoice_payments.go:382](../../../../actions/invoice_payments.go#L382), [invoice_payments.go:443](../../../../actions/invoice_payments.go#L443), [invoice-payment-dialog.tsx:214](../../../../resources/js/features/invoices/components/invoice-payment-dialog.tsx#L214).

## Formula and rounding

Require paid status and a coverage date. With supply_date use the account day for issue and due dates, the entered day for supply and its exchange lookup, and the coverage date for paid status. Reject future supply, supply after coverage or missing coverage. For Czech VAT payers without an explicit date, the paid-final election assumes delivery at full payment. The issue day still follows the account day and the rate follows the assumed delivery date. The ordinary nonpayer path retains the coverage day.

## Expected calculation and worked example

With delivery on 13 October and full payment on 15 October, entering 13 October keeps the supply date distinct from payment. The request rolls back when given a future delivery.

## Edge cases

A payment alone does not establish delivery. Bank pairing without evidence retains the default. Review earlier partial payments separately for advance obligations.

## Tests

[document_amounts_regression_test.go:83](../../../../tests/feature/document_amounts_regression_test.go#L83), [payment_dates_test.go:61](../../../../tests/feature/payment_dates_test.go#L61).
