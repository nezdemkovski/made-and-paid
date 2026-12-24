# SUP-15 · Statement date and row handling

[Register](../../README.md) · [Shared / services](../../support.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Accept supported bank date formats and skip unusable rows consistently.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[csv.go](../../../../support/statements/csv.go#L122), [csv.go](../../../../support/statements/csv.go#L195)

## Formula and rounding

Read a leading ISO date or day/month/year with slash or dot separators. Add 2000 to two-digit years, unlike GPC’s 1970 pivot. Skip invalid dates before checking the amount. An invalid amount aborts with the one-based data row. Skip zero amounts.

## Expected calculation and worked example

The CSV date 2/3/70 is read as 2 March 2070. A zero amount on that date produces no movement.

## Edge cases

Check that an invalid date skips the row before an invalid amount is examined.

## Tests

Related scenarios: [test](../../../../support/statements/statements_test.go#L76).
