# MOD-01 · Inventory price precision

[Register](../../README.md) · [Shared / models](../../backend.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Reject prices outside the unit price range.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[FitsInventoryPrice](../../../../models/inventory.go#L93), [scale](../../../../support/tax/reports/conversion.go#L10)

## Formula and rounding

Stock price magnitude must be strictly below 100,000,000,000 and scale at most five. Thus 99,999,999,999.99999 fits, 100,000,000,000 and 0.000001 fail. The predicate alone does not reject negative prices.

## Expected calculation and worked example

99,999,999,999.99999 fits the five-place scale.

## Edge cases

100,000,000,000 reaches the excluded upper bound.

## Tests

Related scenarios: [inventory cases](../../../../tests/feature/inventory_test.go).
