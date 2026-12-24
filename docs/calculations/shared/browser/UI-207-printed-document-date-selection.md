# UI-207 · Printed document date selection

[Register](../../README.md) · [Browser and templates](../../frontend.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 24 December 2026 at `8e85d69`

## Purpose

Choose which calendar dates appear in the ordered date list for a printed document.

## Legal basis

This rule selects existing dates for print. It does not determine the tax point, payment deadline or legal filing period.

## Current implementation

[Date list](../../../../support/documents/page.go#L193) · [Raw layout values](../../../../support/documents/page.go#L216)

## Formula and rounding

Start with issue date. Include the supplied taxable date for a VAT payer when the document is neither a proforma nor an estimate. Append expiry for an estimate, payment received date for a payment tax document, or due date otherwise. Omit empty fields. Format existing dates in the document language.

## Expected calculation and worked example

For an invoice issued 2 October with supply on 1 October and due on 16 October, a VAT payer sees 2, 1 and 16 October in that order. A proforma retains only 2 and 16 October.

## Edge cases

The date list follows label order even when dates are out of chronological order. Layouts reading raw fields can access the stored due date separately. For estimates the raw due date is replaced by the expiry date.

## Tests

[TestPrintedDates](../../../../support/documents/page_test.go#L74) covers a payer, a nonpayer, a proforma, a payment tax document and an estimate.
