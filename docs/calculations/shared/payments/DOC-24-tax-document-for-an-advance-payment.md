# DOC-24 · Tax document for an advance payment

[Register](../../README.md) · [Shared / payments](../../documents.md)

**Verification status** Verified

**Last verified** 24 December 2026 for the stated scope

**Code reviewed** 24 December 2026

## Purpose

Document VAT on the amount received against a proforma.

## Legal basis

**Scope** Czech transactions, December 2026

For a sufficiently identified supply, [VAT Act § 20a(2–3)](https://www.zakonyprolidi.cz/cs/2004-235#p20a) uses the receipt date. [§ 28(8)](https://www.zakonyprolidi.cz/cs/2004-235#p28) generally allows 15 days for issue. [§ 29(1)(g–h)](https://www.zakonyprolidi.cz/cs/2004-235#p29) distinguishes the actual issue date and the receipt date when different. Both immediate and deferred Czech issuance use the account day as the issue date and the receipt for the tax point. The application does not enforce the 15-day deadline.

## Current implementation

[invoice_payments.go:86](../../../../actions/invoice_payments.go#L86), [invoice_payments.go:318](../../../../actions/invoice_payments.go#L318), [invoice_payments.go:445](../../../../actions/invoice_payments.go#L445).

## Formula and rounding

For Czech issuance use the account day for issue and due dates. Keep the receipt day for VAT, the payment reference text and the rate lookup under [§ 4(8)](https://www.zakonyprolidi.cz/cs/2004-235#p4). Create one inclusive unit per allocation with whole-unit rounding off. A missing listed daily rate blocks issue. For Czech currencies missing from the daily table, require an applicable fixed quote. Other regimes without a daily provider can reuse the proforma quote.

## Expected calculation and worked example

Payment on 3 November with a 24.495 fixing and deferred issue on 5 November produces a 5 November document with 3 November as tax point and the earlier fixing.

## Edge cases

An unlisted AED payment for 121 fails without a payment-day quote and leaves no bank movement. With an applicable rate of 6.1, the result is 738.10 CZK including 128.10 VAT. The operator supplies evidence of the rate policy. The calculation does not certify issuance timeliness.

## Tests

[api_invoices_test.go:197](../../../../tests/feature/api_invoices_test.go#L197), [api_invoices_test.go:215](../../../../tests/feature/api_invoices_test.go#L215).

[Unlisted currency and backfilled payment](../../../../tests/feature/api_invoices_test.go#L531) · [Issued and taxable reports](../../../../tests/feature/invoice_advances_test.go#L336).
