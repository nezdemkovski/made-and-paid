# BANK-07 · Account matching tolerance

[Register](../../README.md) · [Shared / banking](../../operations.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Apply only the permitted local difference when payment adjustment is enabled.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[paymentAdjustmentLimit](../../../../actions/bank_pairing.go#L81), [adjustmentLimitIn](../../../../actions/bank_pairing.go#L92)

## Formula and rounding

If the account disables payment adjustment, return zero. Otherwise select the matching tolerance by company country and account currency. Default to zero. See [DOC-31](../payments/DOC-31-payment-matching-tolerance.md) for the comparison.

## Expected calculation and worked example

For a Czech company with adjustment enabled, a CZK account allows 1.99 while a EUR account allows zero.

## Edge cases

Check that disabling adjustment on the CZK account also gives zero.

## Tests

See [bank pairing](../../../../tests/feature/bank_pairing_test.go) for the related workflow. Coverage of the exact example and boundary above has not been established.
