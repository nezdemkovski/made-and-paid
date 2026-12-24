# BANK-04 · Credit and debit columns

[Register](../../README.md) · [Shared / banking](../../operations.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Choose one signed movement from the available amount fields.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[amount](../../../../support/statements/csv.go#L233)

## Formula and rounding

A single amount column takes priority. Otherwise keep credit as entered or use −abs(debit). Reject two nonzero columns.

## Expected calculation and worked example

With no general amount column, blank credit and debit −40 produce −40.

## Edge cases

Check that nonzero credit and debit on the same row cause rejection.

## Tests

See [csv](../../../../support/statements/csv_test.go) for the related workflow. Coverage of the exact example and boundary above has not been established.
