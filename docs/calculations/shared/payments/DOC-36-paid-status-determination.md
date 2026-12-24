# DOC-36 · Paid status determination

[Register](../../README.md) · [Shared / payments](../../documents.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Decide whether a newly booked payment closes the document.

## Legal basis

**Scope** Czech transactions, December 2026

[Civil Code § 1908](https://www.zakonyprolidi.cz/cs/2012-89#p1908) ties discharge to performance. A 90 principal covered by 60 and 30 fits that rule if both payments are effective and allocated to principal. A manual paid flag after only 60 can leave 30 outstanding. Treat the flag as workflow state and check the payment records before certifying settlement.

## Current implementation

[CoveredBy](../../../../models/invoice.go#L256), [addExpensePayment](../../../../actions/expense_payments.go#L165)

## Formula and rounding

P is the [sum of payments](DOC-32-booked-payment-total.md). D is total less advances.

An invoice is covered when P ≥ D for nonnegative D or P ≤ D for negative D. Expenses require P ≥ total. Explicit MarkAsPaid overrides the decision when adding payment.

## Expected calculation and worked example

A 90 expense with payments of 60 and 30 becomes paid after the second payment.

## Edge cases

Check that an explicit false MarkAsPaid overrides full coverage.

## Tests

Related scenarios: [test](../../../../tests/feature/invoice_payments_test.go#L96).
