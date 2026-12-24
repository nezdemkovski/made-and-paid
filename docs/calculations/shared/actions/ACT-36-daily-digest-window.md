# ACT-36 · Daily digest window

[Register](../../README.md) · [Shared / actions](../../actions.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Group yesterday's unresolved tasks and today's due steps.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[digestSections](../../../../actions/notifications.go#L207)

## Formula and rounding

Daily digests include unresolved visible tasks created from yesterday’s local midnight through just before today’s midnight, grouped by subscription in chronological order. Separately include today’s incomplete steps on open deals when subscribed.

## Expected calculation and worked example

For June 2 include a task created June 1 at 00:00 local and exclude one created June 2 at 00:00.

## Edge cases

Use adjacent local midnights across daylight saving changes.

## Tests

See [notifications](../../../../tests/feature/notifications_test.go) for the related workflow. Coverage of the exact example and boundary above has not been established.
