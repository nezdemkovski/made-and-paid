# ACT-20 · Ledger deletion eligibility

[Register](../../README.md) · [Shared / actions](../../actions.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Protect accounts still linked to documents or money movements.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[withLedgerUsage](../../../../actions/bank.go#L232)

## Formula and rounding

A ledger account is marked deletable only when it is not the default and has zero movements and zero invoice references. The invoice count has no draft or deletion filter.

## Expected calculation and worked example

A nondefault account with zero movements and one invoice reference is ineligible.

## Edge cases

A default account remains ineligible even when empty.

## Tests

See [bank](../../../../tests/feature/bank_test.go) for the related workflow. Coverage of the exact example and boundary above has not been established.
