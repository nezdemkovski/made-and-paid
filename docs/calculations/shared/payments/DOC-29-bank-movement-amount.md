# DOC-29 · Bank movement amount

[Register](../../README.md) · [Shared / payments](../../documents.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Record the actual movement in the bank account currency.

## Legal basis

**Scope** Czech transactions, December 2026

[Accounting Act § 11(1)](https://www.zakonyprolidi.cz/cs/1991-563#p11) requires an amount describing the event. A bank statement debit of CZK 2,510 can settle a EUR 100 expense. The bank ledger records −2,510 and the expense receives 100. Sign and precision validation cannot establish the bank’s actual conversion or separate a fee. Any accounting valuation must also consider [§ 24d(6)](https://www.zakonyprolidi.cz/cs/1991-563#p24d) for actual currency purchases and sales.

## Current implementation

[paymentAmountsOf](../../../../actions/payment_accounts.go#L86), [paymentMovement](../../../../actions/payments.go#L172)

## Formula and rounding

When bank and document currencies differ, require a nonzero bank amount of the same sign. Validate document, bank and local precision independently. A new movement uses the bank amount for differing currencies and the document amount for matching currencies. A supplied same-currency bank amount is precision-checked and then ignored. Expenses reverse the movement sign.

## Expected calculation and worked example

A EUR 100 expense paid from an eligible CZK bank account with bank amount 2,510 produces a −2,510 CZK movement.

## Edge cases

Check that opposite signs between payment and bank amount fail validation.

## Tests

Related scenarios: [test](../../../../tests/feature/payment_currency_test.go#L36).
