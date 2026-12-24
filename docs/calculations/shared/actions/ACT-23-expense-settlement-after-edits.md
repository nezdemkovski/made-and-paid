# ACT-23 · Expense settlement after edits

[Register](../../README.md) · [Shared / actions](../../actions.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Reassess payment completion when an expense total changes.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[expense update](../../../../actions/expenses.go#L345), [coverage](../../../../actions/expenses.go#L374), [invoice](../../../../actions/invoices.go#L152)

## Formula and rounding

When expense total changes, reopen a paid expense and clear its paid date if paid is below the new total. Positive payments at or above the new total trigger completion-date recalculation. Both invoice and expense edits block currency changes with a nonzero paid balance.

## Expected calculation and worked example

Raising a paid expense from 70 to 80 with 70 received reopens it.

## Edge cases

A nonzero paid balance prevents a currency change.

## Tests

See [document update integrity](../../../../tests/feature/document_update_integrity_test.go) for the related workflow. Coverage of the exact example and boundary above has not been established.
