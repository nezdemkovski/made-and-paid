# SUP-07 · Amount spelling

[Register](../../README.md) · [Shared / services](../../support.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Express whole and fractional currency units in words where supported.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[words.go](../../../../support/documents/words.go#L36), [words.go](../../../../support/documents/words.go#L98)

## Formula and rounding

Split the absolute integer into groups of three through billions. Express nonzero minor units as an integer over 10 raised to the currency scale. Czech CZK uses named minor units and inflects counts as one, two to four, or other. Missing spelling support returns an empty string.

## Expected calculation and worked example

In English, KWD 0.307 becomes “Zero KWD and 307/1000”.

## Edge cases

Check that a language without a supported spelling returns an empty result.

## Tests

Related scenarios: [test](../../../../support/documents/words_test.go#L11).
