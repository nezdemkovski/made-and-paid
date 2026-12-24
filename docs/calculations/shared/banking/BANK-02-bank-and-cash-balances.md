# BANK-02 · Bank and cash balances

[Register](../../README.md) · [Shared / banking](../../operations.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Show the opening balance adjusted by all signed account movements.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[withLedgerUsage](../../../../actions/bank.go#L228)

## Formula and rounding

Bank or cash balance = opening balance + sum of signed movements, defaulting to zero for an empty sum. Any movement locks the currency.

## Expected calculation and worked example

Opening 1,000 plus 250 received and 80 spent gives 1,170.

## Edge cases

Check that opposite movements netting to zero still lock the currency.

## Tests

See [bank](../../../../tests/feature/bank_test.go) for the related workflow. Coverage of the exact example and boundary above has not been established.
