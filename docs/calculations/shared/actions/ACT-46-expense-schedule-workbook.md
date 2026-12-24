# ACT-46 · Expense schedule workbook

[Register](../../README.md) · [Shared / actions](../../actions.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Show the amount of one occurrence for each configured schedule.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[ExpenseGeneratorsSheet](../../../../actions/spreadsheets.go#L116)

## Formula and rounding

The expense schedule workbook includes active and inactive schedules. Each row shows interval count, next date and stored subtotal and total for one occurrence in its currency. It does not multiply by future occurrences.

## Expected calculation and worked example

A monthly schedule of 100 net and 121 total shows 100 and 121 even if twelve occurrences remain.

## Edge cases

An inactive schedule still appears.

## Tests

See [spreadsheets](../../../../tests/feature/spreadsheets_test.go) for the related workflow. Coverage of the exact example and boundary above has not been established.
