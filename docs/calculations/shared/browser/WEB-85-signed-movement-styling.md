# WEB-85 · Signed movement styling

[Register](../../README.md) · [Shared / browser](../../frontend.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Determine direction and emphasis from the original amount text.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[movement-table.tsx:72](../../../../resources/js/features/bank/components/movement-table.tsx#L72), [todo-text.tsx:19](../../../../resources/js/features/todos/components/todo-text.tsx#L19), [Index.tsx:48](../../../../resources/js/pages/Bank/Accounts/Index.tsx#L48), [Overview.tsx:67](../../../../resources/js/pages/Bank/Overview.tsx#L67), [Period.tsx:34](../../../../resources/js/pages/Reports/Period.tsx#L34), [Tags.tsx:97](../../../../resources/js/pages/Reports/Tags.tsx#L97)

## Formula and rounding

A leading minus sign selects outgoing movement tasks, destructive bank tones and negative report styling. Unlike dashboard checks, these tests also match signed zero.

## Expected calculation and worked example

The ASCII amount “-12” selects outgoing styling.

## Edge cases

Check “-0.00” against the dashboard’s zero handling.

## Tests

Related workflow: [bank.spec.ts](../../../../tests/e2e/tests/bank.spec.ts). Coverage of the exact example and boundary above has not been established.
