# DATE-06 · Overlapping forecast windows

[Register](../../README.md) · [Shared / schedules](../../operations.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Count planned documents in every applicable horizon.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[horizonsOf and count](../../../../actions/recurring.go#L96)

## Formula and rounding

Forecast windows include both endpoints through schedule end. Cutoffs are today + 29 days, December 31 and today + 12 months − 1 day. One occurrence can count in several windows.

## Expected calculation and worked example

Starting 1 December 2026, an occurrence on 30 December enters the 30-day, year-end and rolling-year totals.

## Edge cases

Check 31 December, one day beyond this 30-day window.

## Tests

See [dashboard](../../../../tests/feature/dashboard_test.go) for the related workflow. Coverage of the exact example and boundary above has not been established.
