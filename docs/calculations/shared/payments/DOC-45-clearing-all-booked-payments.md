# DOC-45 · Clearing all booked payments

[Register](../../README.md) · [Shared / payments](../../documents.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Reset payment totals while preserving imported bank entries for reconciliation.

## Legal basis

This is an application rule for recording or validating amounts. It does not determine the legal effect of a payment.

## Current implementation

[payments.go:83](../../../../actions/payments.go#L83), [payments.go:112](../../../../actions/payments.go#L112), [expense_payments.go:103](../../../../actions/expense_payments.go#L103), [invoice_payments.go:190](../../../../actions/invoice_payments.go#L190)

## Formula and rounding

Unpair linked imported movements and reopen their matching tasks. Delete all document payments, sort the removed snapshots by ID for the event, clear the paid date and write zero at the stored total’s scale. Restore the invoice’s sent or open status, or the expense’s open status.

## Expected calculation and worked example

For a total of 180.000 and two payments of 100.000 and 80.000, clearing both writes 0.000 and removes the completion date. A matched statement entry becomes unpaired.

## Edge cases

Check an imported movement alongside one created from a booked payment. Only imported rows enter the release query.

## Tests

Related scenarios include [expense_payments_test.go:44](../../../../tests/feature/expense_payments_test.go#L44).
