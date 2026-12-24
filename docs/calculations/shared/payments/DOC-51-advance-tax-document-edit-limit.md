# DOC-51 · Advance tax document edit limit

[Register](../../README.md) · [Shared / payments](../../documents.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Keep a payment-linked tax document equal to its recorded payment.

## Legal basis

This is an application rule for recording or validating amounts. It does not determine the legal effect of a payment.

## Current implementation

[invoice_build.go:252](../../../../actions/invoice_build.go#L252), [invoice_payments.go:370](../../../../actions/invoice_payments.go#L370)

## Formula and rounding

When editing a tax document linked to a proforma, compare both recalculated total and payable with the existing paid amount. Reject the line change if either differs. This is exact numerical equality after document calculation, without a matching tolerance.

## Expected calculation and worked example

A payment of 121 supports 100 net plus 21 VAT. Changing the lines to 200 net plus 42 VAT gives 242 and is refused. A note-only edit retaining 121 passes this check.

## Edge cases

A total of 121 and a payable of 120 would also fail. Equal totals alone do not ensure identical VAT groups.

## Tests

Related scenarios include [payment_advances_cases_test.go:55](../../../../tests/feature/payment_advances_cases_test.go#L55), [invoice_advances_test.go:299](../../../../tests/feature/invoice_advances_test.go#L299).
