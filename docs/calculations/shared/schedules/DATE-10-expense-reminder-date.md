# DATE-10 · Expense reminder date

[Register](../../README.md) · [Shared / schedules](../../operations.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Flag an upcoming expense while there is still time to pay.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[ScanTodos](../../../../actions/todos.go#L252)

## Formula and rounding

Raise a task for an open expense with reminders enabled when it is due exactly three days from today.

## Expected calculation and worked example

On 10 May an open expense due 13 May with reminders enabled qualifies for a task.

## Edge cases

Check an otherwise identical expense due 12 May.

## Tests

See [notifications](../../../../tests/feature/notifications_test.go) for the related workflow. Coverage of the exact example and boundary above has not been established.
