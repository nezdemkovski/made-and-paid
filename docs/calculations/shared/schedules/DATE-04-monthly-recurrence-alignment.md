# DATE-04 · Monthly recurrence alignment

[Register](../../README.md) · [Shared / schedules](../../operations.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Keep the intended issue day across short months.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[First and Next](../../../../support/recurrence/recurrence.go#L27)

## Formula and rounding

Start on the given date or the last day of its month. Step by at least one unit. Monthly schedules restore the requested day after a shorter month, capped at month end.

## Expected calculation and worked example

A monthly schedule starting 31 January 2026 runs on 28 February and then 31 March.

## Edge cases

Check February in a leap year and a zero step count.

## Tests

See [recurrence](../../../../support/recurrence/recurrence_test.go#L29) for the related workflow. Coverage of the exact example and boundary above has not been established.
