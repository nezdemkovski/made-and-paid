# DOC-05 · Proportional allocation

[Register](../../README.md) · [Shared / documents](../../documents.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Allocate a share at the target currency precision.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[ProportionAt](../../../../support/tax/decimal/proportion.go#L19)

## Formula and rounding

Allocate R(amount) × part / total in minor units, rounding the result. Zero denominators give zero. Large products use quotient and remainder decomposition. Restore the sign last.

R rounds to the result currency’s precision. R₀ rounds to a whole unit.

## Expected calculation and worked example

One third of EUR 10.00 rounds to EUR 3.33.

## Edge cases

Check that a zero denominator returns zero.

## Tests

Related scenarios: [test](../../../../support/tax/decimal/decimal_test.go#L124).
