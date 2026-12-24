# DOC-31 · Payment matching tolerance

[Register](../../README.md) · [Shared / payments](../../documents.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 24 December 2026 against `c569ad6` · [Refactor review](../../reviews.md#financial-calculation-refactor--24-december-2026)

## Purpose

Compare a movement with an open balance in either direction.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[PaymentMatch](../../../../support/tax/documents/pairing.go#L15)

## Formula and rounding

Bank matching uses the absolute difference between remaining balance and absolute movement amount. Match within tolerance. Coverage requires a match or an absolute amount at least as large as the balance.

## Expected calculation and worked example

An outgoing movement of −98.01 against 100.00 with a 1.99 tolerance matches and covers the balance.

## Edge cases

Check that −98.00 falls outside the same tolerance.

## Tests

Related scenarios: [test](../../../../support/tax/documents/pairing_test.go#L9).
