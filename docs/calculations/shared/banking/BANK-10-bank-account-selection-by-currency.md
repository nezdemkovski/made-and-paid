# BANK-10 · Bank account selection by currency

[Register](../../README.md) · [Shared / banking](../../operations.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Choose a bank account for a document when the user has not picked one.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[PickBankAccount](../../../../actions/banking.go#L14), [ActiveBankAccounts](../../../../actions/banking.go#L35)

## Formula and rounding

Rank active bank accounts in the company by default flag descending then ID ascending. With automatic currency selection enabled, prefer a matching default, then the first currency match. Otherwise take the first ranked account. Cash registers are excluded.

## Expected calculation and worked example

With default CZK account 7 and active EUR accounts 4 and 9, an EUR document selects 4 when matching is enabled and 7 when disabled.

## Edge cases

With no matching currency, use the first ranked bank. With no active bank, return no selection.

## Tests

Related scenarios in [banking](../../../../tests/feature/banking_test.go#L114). Exact boundary coverage has not been established.
