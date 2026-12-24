# DOC-03 · Intermediate decimal arithmetic

[Register](../../README.md) · [Shared / documents](../../documents.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Preserve precision when operands have different scales.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[source](../../../../support/tax/decimal/decimal.go#L109)

## Formula and rounding

Match precision for addition and subtraction. Sum starts at 0.00. Multiplication and division apply Upscale(6) and Upscale(8) to the first operand respectively. Ceil increments the rounded integer when below the input.

## Expected calculation and worked example

Adding 1.2 and 0.034 gives 1.234 in either order.

## Edge cases

Check that the ceiling of −1.2 is −1.

## Tests

Related scenarios: [test](../../../../support/tax/decimal/decimal_test.go#L86).
