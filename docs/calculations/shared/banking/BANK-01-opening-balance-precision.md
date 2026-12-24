# BANK-01 · Opening balance precision

[Register](../../README.md) · [Shared / banking](../../operations.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Reject opening balances that would lose significant digits.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[openingBalance](../../../../actions/bank.go#L271)

## Formula and rounding

Opening balances must fit the currency precision. Excess significant digits return BALANCE_PRECISION_INVALID.

## Expected calculation and worked example

EUR 123.450 fits as 123.45. EUR 123.451 returns BALANCE_PRECISION_INVALID.

## Edge cases

Check that JPY rejects a nonzero fraction.

## Tests

See [bank](../../../../tests/feature/bank_test.go) for the related workflow. Coverage of the exact example and boundary above has not been established.
