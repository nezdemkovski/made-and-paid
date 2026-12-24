# ACT-84 · Bank and cash account text limits

[Register](../../README.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 24 December 2026 against the working tree

## Purpose

Limit account labels and movement notes independently.

## Legal basis

The application sets these limits for this workflow. No statutory threshold applies to this product choice.

## Current implementation

[bank.go](../../../../actions/bank.go#L81) · [bank.go](../../../../actions/bank.go#L305) · [bank.go](../../../../actions/bank.go#L353) · [settings_defaults.go](../../../../actions/settings_defaults.go#L93)

## Formula and rounding

Bank accounts, cash registers and ledger account edits accept names up to 255 characters. A movement note allows up to 1,000 characters.

## Expected calculation and worked example

A 256-character bank name fails. A movement note of the same length fits.

## Edge cases

When editing a ledger account, a supplied name must be filled.

## Tests

[bank_test.go](../../../../tests/feature/bank_test.go) · [banking_test.go](../../../../tests/feature/banking_test.go)

These tests exercise related workflows. Direct coverage of each boundary has not been established.
