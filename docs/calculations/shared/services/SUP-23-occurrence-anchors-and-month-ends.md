# SUP-23 · Occurrence anchors and month ends

[Register](../../README.md) · [Shared / services](../../support.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Keep a recurring schedule anchored across short months.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[recurrence.go](../../../../support/recurrence/recurrence.go#L19), [recurrence.go](../../../../support/recurrence/recurrence.go#L49)

## Formula and rounding

End of month is the first of the following month minus one day. Previous month end is the first of this month minus one day. Occurrence zero is the start or its month end if requested. Repeat Next n times with a minimum step of one. Daily steps add days. Monthly steps select month end when requested, otherwise restore a larger anchor after a clipped month end, capped to the new month. An omitted anchor uses the starting day.

## Expected calculation and worked example

A monthly schedule starting 31 January 2024 gives 29 February at index 1 and 31 March at index 2.

## Edge cases

Check that a daily step after 29 February reaches 1 March even with month-end anchoring.

## Tests

Related scenarios: [test](../../../../support/recurrence/recurrence_test.go#L84).
