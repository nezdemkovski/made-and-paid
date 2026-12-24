# ACT-19 · Ledger movement amount

[Register](../../README.md) · [Shared / actions](../../actions.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Record cash flows in the account currency with the correct direction.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[paymentMovement](../../../../actions/payments.go#L172)

## Formula and rounding

For a new ledger movement use account amount if present, otherwise document payment amount. Preserve the sign for invoices and negate for expenses. Require matching currencies or an account amount. Matching an existing movement does not create another one.

## Expected calculation and worked example

An expense payment of 10 EUR with an account amount of 250 CZK creates a −250 CZK movement.

## Edge cases

Matching an existing movement must not create another.

## Tests

See [bank](../../../../tests/feature/bank_test.go) for the related workflow. Coverage of the exact example and boundary above has not been established.
