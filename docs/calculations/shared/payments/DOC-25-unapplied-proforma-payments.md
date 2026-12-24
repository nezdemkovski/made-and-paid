# DOC-25 · Unapplied proforma payments

[Register](../../README.md) · [Shared / payments](../../documents.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 24 December 2026

## Purpose

Prevent a payment from being deducted more than once.

## Legal basis

**Scope** Czech transactions, December 2026

[VAT Act § 20a(2–3)](https://www.zakonyprolidi.cz/cs/2004-235#p20a) determines when the receipt is taxable, and [§ 37a(1)](https://www.zakonyprolidi.cz/cs/2004-235#p37a) deducts previously taxed bases at settlement. The application instead tracks unused gross amounts. The 250 left in the example may already be taxable even if a document is missing. The [GFŘ guidance on advance settlement](https://financnisprava.gov.cz/assets/cs/prilohy/d-seznam-dani/INFORMACE-GFR_k_par37a_ZDPH-zaklad_dane_pri_zmene_sazeb.pdf) explains the difference between the supply base and previously taxed bases. Blocking cancellation is a product safeguard. Refunding money and correcting the tax basis are separate operations.

## Current implementation

[advancesFromProforma](../../../../actions/invoice_settlements.go#L55), [Issued](../../../../models/scopes.go#L12), [Invoice.Actions](../../../../models/invoice.go), [cancellation](../../../../actions/invoices.go)

## Formula and rounding

Untaxed amount = max(0, paid on proforma − issued tax document totals − previously applied direct proforma advances). An issued payment tax document cannot be cancelled. A previously cancelled document blocks settlement through the proforma until it is restored. Only uncancelled, unsettled tax documents with matching customer and currency enter a new settlement.

## Expected calculation and worked example

A proforma paid 1,000 with 600 in tax documents and 150 in direct advances already used leaves 250 untaxed.

## Edge cases

A payment of 121 including 21 VAT against a final gross of 242 leaves 121 payable. The final document shows 42 VAT before the advance and 21 after it. Rejecting cancellation keeps the original 21 in the payment period. For a legacy cancellation the application rejects settlement with ADVANCE_TAX_DOCUMENT_CANCELLED. Restore only if the underlying payment is still valid.

## Tests

Related scenarios: [test](../../../../tests/feature/payment_advances_test.go#L54), [feature test](../../../../tests/feature/invoice_advances_test.go#L364).
