# SUP-06 · Localized number formatting

[Register](../../README.md) · [Shared / services](../../support.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Render decimal values with the selected language’s separators and precision.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[format.go](../../../../support/documents/format.go#L51)

## Formula and rounding

Round to the maximum displayed places, remove fractional trailing zeroes, pad to the minimum and group integer digits in threes from the right. Locale controls separators.

## Expected calculation and worked example

In English, quantity 12345.6789 displays as 12,345.679.

## Edge cases

Check that quantity 2.500 loses trailing zeroes while a currency amount retains required places.

## Tests

Related scenarios: [test](../../../../support/documents/format_test.go#L104).
