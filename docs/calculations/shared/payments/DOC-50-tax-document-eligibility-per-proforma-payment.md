# DOC-50 · Tax document eligibility per proforma payment

[Register](../../README.md) · [Shared / payments](../../documents.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 24 December 2026 against the working tree

## Purpose

Determine which individual advances can generate tax documents.

## Legal basis

**Scope** Czech transactions, December 2026

[Czech VAT Act § 20a(2–3)](https://www.zakonyprolidi.cz/cs/2004-235#p20a) ties advance taxation to receipt for a sufficiently identified supply. A failed allocation is an application limitation. It cannot decide whether the receipt triggers a tax obligation.

## Current implementation

[Manual issuance](../../../../actions/invoice_payments.go#L86), [payment actions](../../../../actions/invoice_details.go#L119), [MCP preview](../../../../actions/mcp_delivery.go#L108), [automatic follow-up](../../../../actions/invoice_payments.go#L378), [receipt detail](../../../../resources/js/pages/Invoices/Show.tsx), [invoices.go:244](../../../../actions/invoices.go#L244)

## Formula and rounding

A receipt [marked unspecified](../reports/REP-07-linked-payment-tax-source.md) blocks manual issuance and MCP preview. This flag requires a Czech VAT payer and no follow-up document. Manual issuance requires an unlinked positive payment for an identified supply on an issued, undeleted, uncancelled proforma, VAT payer status both in the supplier snapshot and currently, and no nondeleted final invoice. Automatic tax-document follow-up checks the current VAT payer and tries each payment independently of full coverage. Opposite signs across VAT groups suppress automatic issuance while manual issuance reports a split error.

## Expected calculation and worked example

Gross amounts of +1,210 at 21%, −1,210 at 0% and +112 at 12% sum to 112. Booking 56 records the partial payment and issues zero automatic tax documents because the groups have mixed signs.

## Edge cases

A draft final invoice still counts in the manual existence check. A linked payment is protected from individual removal until the link is released.

## Tests

[Unspecified advance refusal](../../../../tests/feature/cash_records_test.go#L83). Related scenarios include [invoice_advances_test.go:139](../../../../tests/feature/invoice_advances_test.go#L139), [api_invoices_test.go:301](../../../../tests/feature/api_invoices_test.go#L301), [api_invoices_test.go:313](../../../../tests/feature/api_invoices_test.go#L313).
