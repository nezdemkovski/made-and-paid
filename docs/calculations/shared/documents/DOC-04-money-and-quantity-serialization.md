# DOC-04 · Money and quantity serialization

[Register](../../README.md) · [Shared / documents](../../documents.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Send amounts and quantities at their respective display scales.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[MarshalJSON](../../../../support/tax/decimal/decimal.go#L41)

## Formula and rounding

Money serializes at currency precision or two places by default. Quantity serializes at up to three places with trailing zeroes removed.

## Expected calculation and worked example

KWD 1.234 and quantity 2.500 serialize as 1.234 and 2.5.

## Edge cases

Check that JPY uses zero fractional places.

## Tests

Related scenarios: [test](../../../../support/tax/decimal/decimal_test.go#L47).
