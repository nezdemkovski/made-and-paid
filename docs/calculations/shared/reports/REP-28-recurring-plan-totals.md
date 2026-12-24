# REP-28 · Recurring plan totals

[Register](../../README.md) · [Shared / reports](../../reports.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Forecast repeated net and gross line values for each horizon.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[RecurringTotals](../../../../support/tax/reports/recurring.go#L25)

## Formula and rounding

For each period multiply each plan’s separate net and gross line sums by its occurrence count. Sum across plans before rounding to the supplied scale.

## Expected calculation and worked example

Three occurrences at 100 net and 121 gross plus two at 50 net and 60 gross yield five occurrences, 400 net and 483 gross.

## Edge cases

Check fractional line amounts where rounding each occurrence changes the combined value.

## Tests

See [generators](../../../../tests/feature/generators_test.go) for the related workflow. Coverage of the exact example and boundary above has not been established.
