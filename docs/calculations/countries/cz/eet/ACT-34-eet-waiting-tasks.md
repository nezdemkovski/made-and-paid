# ACT-34 · EET waiting tasks

[Register](../../../README.md) · [Czechia / eet](../../../actions.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Surface sales still awaiting fiscal processing after a day.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[ScanTodos](../../../../../actions/todos.go#L270)

## Formula and rounding

With EET enabled, raise one task per pending or certificate-waiting sale whose sale time is strictly more than 24 hours ago.

## Expected calculation and worked example

A pending sale at 09:00 Monday qualifies by 09:01 Tuesday in the same offset.

## Edge cases

At exactly 24 hours it does not qualify.

## Tests

See [eet](../../../../../tests/feature/eet_test.go#L654) for the related workflow. Coverage of the exact example and boundary above has not been established.
