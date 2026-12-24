# REP-34 · Average payment delay

[Register](../../README.md) · [Shared / reports](../../reports.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Measure when a contact pays relative to due dates.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[ContactOverviewOf](../../../../actions/contact_details.go#L110)

## Formula and rounding

Delay = rounded mean days from due date to payment over all time, including negative values. Expenses without a due date use issue date.

## Expected calculation and worked example

One payment four days early and one eight days late yield an average delay of two days.

## Edge cases

Check an expense with no due date using its issue date.

## Tests

See [contact overview](../../../../tests/feature/contact_overview_test.go) for the related workflow. Coverage of the exact example and boundary above has not been established.
