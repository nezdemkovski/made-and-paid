# DOC-37 · Payment completion date

[Register](../../README.md) · [Shared / payments](../../documents.md)

**Verification status** Verified

**Last verified** 24 December 2026 for the stated scope

**Code reviewed** 24 December 2026 · [Scenario corrections](../../reviews.md#scenario-corrections)

## Purpose

Find the date the running payment total first covers the debt.

## Legal basis

**Scope** Czech transactions, December 2026

[Civil Code § 1957(1)](https://www.zakonyprolidi.cz/cs/2012-89#p1957) dates a transfer to the credit to the creditor’s payment provider’s account. Under [§ 1908](https://www.zakonyprolidi.cz/cs/2012-89#p1908), performance discharges the obligation. With effective credits of 40 and 60 against a single principal of 100, the second credit completes payment regardless of entry order.

The recorded completion date tracks booked coverage of the principal.

## Current implementation

[paymentCompletionDate](../../../../actions/payments.go#L129), [CoveringPayment](../../../../support/tax/documents/allocations.go#L146) · [invoice_payments.go](../../../../actions/invoice_payments.go) · [expense_payments.go](../../../../actions/expense_payments.go)

## Formula and rounding

Order payments by date and ID. Return the first date when cumulative payments cover the signed payable amount. Return no completion date when no installment reaches it.

## Expected calculation and worked example

40 dated 2 May and 60 dated 8 May cover 100 on 8 May regardless of entry order.

## Edge cases

An operational paid status after pairing 191.61 against 193.60 leaves the completion date empty. A separate waiver would require its own evidence.

## Tests

[bank_pairing_test.go](../../../../tests/feature/bank_pairing_test.go) · [allocations_test.go](../../../../support/tax/documents/allocations_test.go) · [invoice_payments_test.go](../../../../tests/feature/invoice_payments_test.go)
