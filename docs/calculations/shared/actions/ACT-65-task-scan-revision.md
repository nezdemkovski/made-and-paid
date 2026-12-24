# ACT-65 · Task scan revision

[Register](../../README.md) · [Shared / actions](../../actions.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Notify clients once when a scan changes tasks.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[ScanTodos](../../../../actions/todos.go#L290), [settleTodos](../../../../actions/todos.go#L336), [announceChange](../../../../actions/live.go#L24)

## Formula and rounding

A task scan sums newly raised expense, deal and EET tasks, superseded deal reminders and resolved rows including superseded expense reminders. A nonzero sum triggers one company revision increment. Each change announcement increments by one.

## Expected calculation and worked example

Two created tasks and one resolved task yield three changes and one revision increment.

## Edge cases

A scan with zero changes emits no revision.

## Tests

See [todos](../../../../tests/feature/todos_test.go) for the related workflow. Coverage of the exact example and boundary above has not been established.
