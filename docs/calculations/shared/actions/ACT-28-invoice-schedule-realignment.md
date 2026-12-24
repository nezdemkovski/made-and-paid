# ACT-28 · Invoice schedule realignment

[Register](../../README.md) · [Shared / actions](../../actions.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Preserve a valid next date after changing recurrence settings.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[invoice schedule](../../../../actions/generators.go#L377)

## Formula and rounding

Restart invoice recurrence from the first scheduled date when start changes or no next date or previous start is available. A restart rejects a past start. Any end before the start is invalid. With the start unchanged, switching to month-end moves the next date to that month’s end. Switching off uses the smaller of the original start day and the last day of the month. Re-enabling a previously nonrecurring schedule without restarting also passes the adjusted date through `generatorResumeOn`.

## Expected calculation and worked example

Turning off month-end for a schedule originally starting on the 15th moves April 30 to April 15.

## Edge cases

An original day of 31 cannot exceed February's last day.

## Tests

See [schedule edits](../../../../tests/feature/schedule_edits_test.go) for the related workflow. Coverage of the exact example and boundary above has not been established.
