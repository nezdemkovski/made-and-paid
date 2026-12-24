# ACT-32 · Deal reminder cutoff

[Register](../../README.md) · [Shared / actions](../../actions.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Raise reminders for unfinished steps that have passed their due date.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[stepView](../../../../actions/deals.go#L227), [ScanTodos](../../../../actions/todos.go#L262)

## Formula and rounding

A deal step is overdue when incomplete and due before today. The step view flags due today by equality. Raise one reminder per overdue incomplete step on open deals, ignoring duplicate keys.

## Expected calculation and worked example

On July 8 an incomplete July 7 step on an open deal qualifies. A July 8 step is due today.

## Edge cases

Rerunning the scan must not create a duplicate reminder.

## Tests

See [deal step todos](../../../../tests/feature/deal_step_todos_test.go) for the related workflow. Coverage of the exact example and boundary above has not been established.
