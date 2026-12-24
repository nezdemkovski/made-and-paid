# SUP-01 · Currency inheritance in arithmetic

[Register](../../README.md) · [Shared / services](../../support.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Keep the currency of the first tagged amount when building a running total.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[decimal.go](../../../../support/tax/decimal/decimal.go#L52), [numeric.go](../../../../support/tax/decimal/numeric.go#L9)

## Formula and rounding

Money addition and subtraction inherit the right-hand currency only when the left currency is unset. No conversion occurs. A missing amount becomes zero in the retained unit. Conversion back to numeric rounds to currency scale, and a nil pointer stays nil.

## Expected calculation and worked example

Adding KWD 1.234 to an untagged zero gives KWD 1.234 on numeric conversion.

## Edge cases

Check that converting a nil money pointer preserves nil.

## Tests

Related scenarios: [test](../../../../support/tax/decimal/decimal_test.go#L30).
