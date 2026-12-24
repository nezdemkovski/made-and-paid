# ACT-33 · Task and movement badges

[Register](../../README.md) · [Shared / actions](../../actions.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 24 December 2026

## Purpose

Count only actionable work visible to the member.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[TodoSummaryOf](../../../../actions/todos.go#L154), [CurrentTodoBadge](../../../../actions/todos.go#L186)

## Formula and rounding

Count unresolved visible tasks by category and sum category counts. [Visibility](../../../../actions/todos.go#L118) requires a nonzero movement for an unpaired payment. For unpaired payments, incoming requires movement amount above zero and outgoing equals total minus incoming. The badge counts unresolved tasks in permitted kinds, subject to EET availability.

## Expected calculation and worked example

Importing +120, −320 and zero produces two tasks, one incoming and one outgoing.

## Edge cases

The list, summary and badge also exclude unpaired tasks linked to an older zero movement.

## Tests

[Mixed import and both filters](../../../../tests/feature/todos_test.go#L217) · [Legacy zero](../../../../tests/feature/todos_test.go#L328)
