# SUP-02 · Precision at equal limits

[Register](../../README.md) · [Shared / services](../../support.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Preserve the boundary scale when two values compare equal.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[decimal.go](../../../../support/tax/decimal/decimal.go#L117)

## Formula and rounding

Min and Max return the second operand on equality. This preserves that operand’s scale for subsequent calculations.

## Expected calculation and worked example

Min and Max of 25 followed by 25.00000 both return 25.00000.

## Edge cases

Reverse the operands and check that the resulting scale follows the new second value.

## Tests

Related scenarios: [test](../../../../support/tax/decimal/precision_limits_test.go#L5).
