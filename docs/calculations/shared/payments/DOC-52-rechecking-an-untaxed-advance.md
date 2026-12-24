# DOC-52 · Rechecking an untaxed advance

[Register](../../README.md) · [Shared / payments](../../documents.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Prevent a saved draft or restored invoice from spending a direct proforma payment twice.

## Legal basis

This is an application rule for recording or validating amounts. It does not determine the legal effect of a payment.

## Current implementation

[invoice_settlements.go:140](../../../../actions/invoice_settlements.go#L140), [invoice_build.go:176](../../../../actions/invoice_build.go#L176), [invoices.go:277](../../../../actions/invoices.go#L277)

## Formula and rounding

For the saved direct advance, recompute the [available amount](DOC-25-unapplied-proforma-payments.md) under a lock. Require a matching proforma entry whose available total is at least the saved amount. Run the check when publishing an existing draft without explicit tax document IDs and when restoring an issued invoice. Missing direct advances skip this comparison.

## Expected calculation and worked example

A draft claims 80 from 100 paid. If another invoice has since used 30, only 70 remains and publishing fails. An available 80 would satisfy the comparison.

## Edge cases

Check a fully consumed advance. No positive matching entry remains, so the invoice cannot reclaim its saved amount.

## Tests

Related scenarios include [payment_advances_test.go:14](../../../../tests/feature/payment_advances_test.go#L14), [payment_advances_test.go:54](../../../../tests/feature/payment_advances_test.go#L54).
