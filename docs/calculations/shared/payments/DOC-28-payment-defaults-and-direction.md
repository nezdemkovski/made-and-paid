# DOC-28 · Payment defaults and direction

[Register](../../README.md) · [Shared / payments](../../documents.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Record receipts and refunds in the direction of the open balance.

## Legal basis

**Scope** Czech transactions, December 2026

[Civil Code § 1930(2)](https://www.zakonyprolidi.cz/cs/2012-89#p1930) generally permits partial performance subject to exceptions. A debtor owing 100 may therefore pay 40 although the form offers 100. Today’s date and the direction checks are entry defaults and safeguards. For transfers, compare the entered date with the credit event in [§ 1957(1)](https://www.zakonyprolidi.cz/cs/2012-89#p1957).

## Current implementation

[recordPaymentAmong](../../../../actions/invoice_payments.go#L212), [expensePaymentAmounts](../../../../actions/expense_payments.go#L145)

## Formula and rounding

Default payment amount to remaining balance and date to today. Reject zero. Invoice payment sign must match both payable and outstanding balance. Expenses accept positive amounts.

## Expected calculation and worked example

For an invoice payable of −100 with −40 outstanding, omitting amount records −40 dated today.

## Edge cases

Check that a positive payment against this refund is rejected.

## Tests

Related scenarios: [test](../../../../tests/feature/invoice_payments_test.go#L83).
