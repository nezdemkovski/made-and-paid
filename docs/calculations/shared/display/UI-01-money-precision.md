# UI-01 · Money precision

[Register](../../README.md) · [Shared / display](../../operations.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Format amounts using the currency’s minor units.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[money and storedDecimalInput](../../../../resources/js/lib/format.ts#L26)

## Formula and rounding

Format money at currency precision, defaulting to two places. Stored inputs retain up to 20 decimal places with a formatting ceiling of at least six.

## Expected calculation and worked example

For USD with two fractional places, 12.345 displays numerically as 12.35.

## Edge cases

Check a currency missing from the precision table and a stored value with eight decimals.

## Tests

Related workflow: [currency-precision.spec.ts](../../../../tests/e2e/tests/currency-precision.spec.ts). Coverage of the exact example and boundary above has not been established.
