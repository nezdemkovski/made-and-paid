# BANK-06 · Statement import counts

[Register](../../README.md) · [Shared / banking](../../operations.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Separate new movements from duplicates and summarize pairing outcomes.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[ImportStatementData](../../../../actions/bank_pairing.go#L167), [autoPair](../../../../actions/bank_pairing.go#L258)

## Formula and rounding

Duplicates = parsed rows − inserted rows. Deduplicate by bank account and external ID. Excess currency precision aborts the import. Count paired and unpaired states separately for new movements. If automatic pairing is disabled for that direction, the movement is imported with neither state and increments neither counter.

## Expected calculation and worked example

Of 10 parsed rows, 8 inserted with pairing enabled for every row and 3 paired yield 2 duplicates and 5 new unpaired movements.

## Edge cases

Check that an overprecise value aborts the import without leaving partial rows.

## Tests

See [bank](../../../../tests/feature/bank_test.go) for the related workflow. Coverage of the exact example and boundary above has not been established.
