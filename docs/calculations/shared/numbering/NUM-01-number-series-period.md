# NUM-01 · Number series period

[Register](../../README.md) · [Shared / numbering](../../operations.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Separate sequence counters by the smallest date unit in the format.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[Period](../../../../support/numbering/format.go#L175), [series defaults](../../../../models/number_series.go#L21)

## Formula and rounding

The issue date determines the series period. A month token yields YYYY-MM, otherwise a year token yields YYYY. Without either token the period is empty.

## Expected calculation and worked example

For 7 March 2026, #yyyy#-#mm#-#ddd# uses period 2026-03 and #yy#-#ddd# uses 2026.

## Edge cases

Check that a sequence without date tokens uses an empty period.

## Tests

[Period token cases](../../../../support/numbering/format_test.go#L62) cover both year widths, a month with a year, and a sequence without any date token.
