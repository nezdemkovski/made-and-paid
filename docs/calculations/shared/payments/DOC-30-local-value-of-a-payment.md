# DOC-30 · Local value of a payment

[Register](../../README.md) · [Shared / payments](../../documents.md)

**Verification status** Verified

**Last verified** 24 December 2026 for the stated scope

**Code reviewed** 24 December 2026 · [Scenario corrections](../../reviews.md#scenario-corrections)

## Purpose

Record the local value independently of the invoice rate.

## Legal basis

**Scope** Czech transactions, December 2026

[Accounting Act §§ 24c](https://www.zakonyprolidi.cz/cs/1991-563#p24c) and [24d](https://www.zakonyprolidi.cz/cs/1991-563#p24d) tie conversion to the valuation event and permit defined alternatives including an eligible fixed rate and the actual conversion rate for a qualifying currency exchange. A local bank amount takes priority over an entered local amount. Separate fees must be identified before treating the whole debit as principal.

The checked path uses same-day ČNB fixings when available.

## Current implementation

[localPaymentAmount](../../../../actions/payment_accounts.go#L145), [LocalAmount](../../../../support/tax/reports/conversion.go#L18) · [document_forms.go](../../../../actions/document_forms.go)

## Formula and rounding

Use a qualifying local bank amount, explicit local payment amount or configured rate first. Otherwise request the fixing for the payment date. Round the product to the local currency precision. A future Czech daily fixing requires an explicit amount or a fixed rate.

## Expected calculation and worked example

EUR 40 at 25 gives CZK 1,000. A missing future fixing produces no payment or bank movement.

## Edge cases

Check currency availability, a weekend publication and provider errors. For an unlisted currency the Czech document rate remains a fallback. [German payments](../../countries/de/banking/DE-44-ecb-payment-rate.md) require a published ECB quote or a supplied value.

## Tests

[invoice_payments_test.go](../../../../tests/feature/invoice_payments_test.go) · [expense_payments_test.go](../../../../tests/feature/expense_payments_test.go)
