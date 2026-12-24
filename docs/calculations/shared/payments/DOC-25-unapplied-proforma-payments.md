# DOC-25 · Unapplied proforma payments

[Register](../../README.md) · [Shared / payments](../../documents.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Prevent a payment from being deducted more than once.

## Legal basis

**Scope** Czech transactions, December 2026

[VAT Act § 20a(2–3)](https://www.zakonyprolidi.cz/cs/2004-235#p20a) determines when the receipt is taxable, and [§ 37a(1)](https://www.zakonyprolidi.cz/cs/2004-235#p37a) deducts previously taxed bases at settlement. The application instead tracks unused gross amounts. The 250 left in the example may already be taxable even if a document is missing. Cancellation can also consume this balance without furnishing a selectable advance. Reconcile cancellations and corrections before relying on the figure.

## Current implementation

[advancesFromProforma](../../../../actions/invoice_settlements.go#L55), [Issued](../../../../models/scopes.go#L12)

## Formula and rounding

Untaxed amount = max(0, paid on proforma − issued tax document totals − previously applied direct proforma advances). Cancelled documents enter the subtraction because Issued only excludes drafts and deleted rows. Only uncancelled, unsettled tax documents with matching customer and currency enter a new settlement.

## Expected calculation and worked example

A proforma paid 1,000 with 600 in tax documents and 150 in direct advances already used leaves 250 untaxed.

## Edge cases

Check whether a cancelled tax document should still reduce the available amount.

## Tests

Related scenarios: [test](../../../../tests/feature/payment_advances_test.go#L54), [feature test](../../../../tests/feature/invoice_advances_test.go#L364).
