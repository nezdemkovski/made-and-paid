# BANK-03 · CSV amount parsing

[Register](../../README.md) · [Shared / banking](../../operations.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Convert statement notation to signed decimal values.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[ParseAmount](../../../../support/statements/csv.go#L79)

## Formula and rounding

CSV amounts in parentheses are negative. An empty value parses as zero. In a grouped number with both a comma and a dot, the rightmost separator marks decimals.

## Expected calculation and worked example

The value (1.234,56) imports as −1234.56.

## Edge cases

Check that an empty amount cell parses as zero.

## Tests

See [csv](../../../../support/statements/csv_test.go) for the related workflow. Coverage of the exact example and boundary above has not been established.
