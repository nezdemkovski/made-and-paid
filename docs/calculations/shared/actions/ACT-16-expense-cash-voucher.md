# ACT-16 · Expense cash voucher

[Register](../../README.md) · [Shared / actions](../../actions.md)

**Verification status** Verified

**Last verified** 24 December 2026 for the stated scope

**Code reviewed** 24 December 2026 · [Scenario corrections](../../reviews.md#scenario-corrections)

## Purpose

Keep the written and numeric voucher amounts consistent.

## Legal basis

[Accounting Act § 11](https://www.zakonyprolidi.cz/cs/1991-563#p11) requires the amount and date of the bookable event.

## Current implementation

[ExpenseCashVoucher](../../../../actions/cash_vouchers.go#L58) · [payments.go](../../../../actions/payments.go) · [expenses.go](../../../../handlers/expenses/expenses.go) · [printout-links.tsx](../../../../resources/js/features/printouts/components/printout-links.tsx)

## Formula and rounding

Select a cash payment for this document and company. Use its account amount when supplied, otherwise its payment amount. Print the cash account currency, the same amount in words and the payment date.

## Expected calculation and worked example

A cash payment of 40 against an expense of 120 prints 40 on the date of the payment.

## Edge cases

The default is the latest cash movement by date and ID. A supplied payment ID from another document yields no voucher. Bank payments are excluded.

## Tests

[cash_records_test.go](../../../../tests/feature/cash_records_test.go) · [printouts.spec.ts](../../../../tests/e2e/tests/printouts.spec.ts)
