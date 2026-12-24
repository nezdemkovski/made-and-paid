# ACT-17 · Invoice cash receipt

[Register](../../README.md) · [Shared / actions](../../actions.md)

**Verification status** Verified

**Last verified** 24 December 2026 for the stated scope

**Code reviewed** 24 December 2026 · [Scenario corrections](../../reviews.md#scenario-corrections)

## Purpose

Determine the amount and date printed on the receipt.

## Legal basis

[Civil Code § 1949](https://www.zakonyprolidi.cz/cs/2012-89#p1949) concerns confirmation of actual performance. This check covers the amount and date only.

## Current implementation

[InvoiceCashReceipt](../../../../actions/cash_vouchers.go#L74) · [payments.go](../../../../actions/payments.go) · [invoices.go](../../../../handlers/invoices/invoices.go) · [printout-links.tsx](../../../../resources/js/features/printouts/components/printout-links.tsx)

## Formula and rounding

Select a cash payment for this document and company. Use its account amount when supplied, otherwise its payment amount. Print the cash account currency, the same amount in words and the payment date.

## Expected calculation and worked example

Two receipts of 25 and 30 give two independently selectable printouts. An unpaid invoice produces none.

## Edge cases

The default is the latest cash movement by date and ID. A supplied payment ID from another document yields no voucher. Bank payments are excluded.

## Tests

[cash_records_test.go](../../../../tests/feature/cash_records_test.go) · [printouts.spec.ts](../../../../tests/e2e/tests/printouts.spec.ts)
