# DATE-05 · Resuming a schedule

[Register](../../README.md) · [Shared / schedules](../../operations.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Skip missed dates without skipping an occurrence due today.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[invoices](../../../../actions/resumed_generators.go#L98), [expenses](../../../../actions/resumed_generators.go#L158)

## Formula and rounding

Resume skips occurrences strictly before today. Expenses increment the occurrence counter for each skip and respect the end date.

## Expected calculation and worked example

Resuming on 15 March with monthly dates on 15 January, February and March skips two and keeps 15 March.

## Edge cases

Check an end date earlier than the first remaining occurrence.

## Tests

See [generator resume dates](../../../../tests/feature/generator_resume_dates_test.go) for the related workflow. Coverage of the exact example and boundary above has not been established.
