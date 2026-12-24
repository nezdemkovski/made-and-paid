# NUM-02 · Next available document number

[Register](../../README.md) · [Shared / numbering](../../operations.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Find an unused number within the sequence width.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[NextNumber](../../../../actions/numbering.go#L132), [MaxSequence](../../../../support/numbering/format.go#L158)

## Formula and rounding

Search from the last sequence + 1 through 10ⁿ − 1 for n digits. Take the first unused number for the company and document type. Exhaustion returns an error.

## Expected calculation and worked example

For INV-#dd# with last sequence 7 and INV-08 already taken, the next number is INV-09.

## Edge cases

Check that a two-digit series ending at 99 reports exhaustion.

## Tests

[Skipping an occupied number](../../../../tests/feature/number_series_test.go#L85) advances from 0001 past 0002. [Series exhaustion](../../../../tests/feature/number_series_test.go#L98) checks the error after F9. [Sequence width](../../../../support/numbering/format_test.go#L76) checks the four-digit maximum.
