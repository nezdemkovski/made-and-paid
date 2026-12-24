# DOC-05 · Proportional allocation

[Register](../../README.md) · [Shared / documents](../../documents.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 24 December 2026

## Purpose

Allocate a share at the requested precision and preserve fractional contributions when combining capped percentages.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[ProportionAt](../../../../support/tax/decimal/proportion.go#L19) · [CappedPercentages](../../../../support/tax/decimal/proportion.go#L88)

## Formula and rounding

Allocate R(amount) × part / total in minor units, rounding the result. Zero denominators give zero. Large products use quotient and remainder decomposition. Restore the sign last.

R rounds to the result currency’s precision. R₀ rounds to a whole unit.

For [mixed Czech expense rates](../../countries/cz/income-tax/TAX-03-percentage-expense-allowance.md), the inputs are nonnegative amounts in hundredths and whole percentages. Represent each share as whole units and a remainder with a common denominator. Multiply by the percentage using repeated doubling, limit each contribution in ten-thousandths and combine the remainders. The helper keeps seven more decimal places and a final digit indicating any remaining fraction. This preserves which side of a rounding boundary the result falls on. The estimate rounds only the displayed amount.

## Expected calculation and worked example

One third of EUR 10.00 rounds to EUR 3.33.

## Edge cases

A zero denominator returns zero. The mixed-rate calculation assumes the sum of the weights fits in signed 64-bit minor units and the combined caps fit at twelve decimal places.

## Tests

[Amounts immediately around a half-cent and a cap with a fractional excess](../../../../support/tax/decimal/proportion_test.go)

Related scenarios: [test](../../../../support/tax/decimal/decimal_test.go#L124).
