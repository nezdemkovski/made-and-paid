# BANK-09 · Account usage checks

[Register](../../README.md) · [Shared / banking](../../operations.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Protect bank and cash accounts with existing financial records.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[BankAccountUsage](../../../../actions/bank.go#L262), [RefuseCurrencyChange](../../../../actions/bank.go#L278), [DeleteCashRegister](../../../../actions/bank.go#L372), [DeleteBankAccount](../../../../actions/settings_defaults.go#L154)

## Formula and rounding

Count bank movements and invoices separately by account ID without date, status or deletion filters. A currency change and the cash register deletion check use movement count > 0. Bank deletion rejects the default account and blocks either positive count. Foreign key references can also block deletion.

## Expected calculation and worked example

A nondefault bank with no movements and two linked drafts has counts 0 and 2. The currency usage check passes but bank deletion fails.

## Edge cases

An unchanged or empty currency bypasses the currency change check. A movement of any amount contributes one row.

## Tests

Related scenarios in [bank](../../../../tests/feature/bank_test.go#L348). Exact boundary coverage has not been established.
