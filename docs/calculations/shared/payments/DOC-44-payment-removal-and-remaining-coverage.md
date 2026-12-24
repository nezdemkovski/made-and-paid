# DOC-44 · Payment removal and remaining coverage

[Register](../../README.md) · [Shared / payments](../../documents.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Recalculate whether the surviving payments still cover a paid document.

## Legal basis

This is an application rule for recording or validating amounts. It does not determine the legal effect of a payment.

## Current implementation

[invoice_payments.go:132](../../../../actions/invoice_payments.go#L132), [expense_payments.go:116](../../../../actions/expense_payments.go#L116), [invoice.go:280](../../../../models/invoice.go#L292), [payments.go:97](../../../../actions/payments.go#L97)

## Formula and rounding

After deleting one payment, sum the remaining records. Reopen a paid invoice if the sum is zero or no longer covers the signed payable. Restore sent status if previously sent, otherwise open. Reopen a paid expense if the sum is zero or below total. Clear the paid date when reopening. If still covered, recompute the first covering date from the surviving payments.

## Expected calculation and worked example

An invoice payable of 600 has 600 on 31 December and 500 on 2 January. Removing the 500 leaves it paid on 31 December. Removing the 600 instead leaves 500 and reopens it.

## Edge cases

A remaining payment of −40 does not cover a refund payable of −100. A document already open skips the paid-status branch.

## Tests

Related scenarios include [payment_dates_test.go:38](../../../../tests/feature/payment_dates_test.go#L38), [invoice_payments_test.go:96](../../../../tests/feature/invoice_payments_test.go#L96).
