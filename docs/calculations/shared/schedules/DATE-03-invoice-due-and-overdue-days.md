# DATE-03 · Invoice due and overdue days

[Register](../../README.md) · [Shared / schedules](../../operations.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Show the signed time until payment and elapsed overdue days.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[OverdueDays](../../../../models/invoice.go#L277)

## Formula and rounding

Days until due = due date − today for an unpaid invoice, otherwise null. Days overdue = today − due date only when displayed as overdue, otherwise zero.

## Expected calculation and worked example

On 13 March an overdue invoice due 10 March has −3 days until due and 3 days overdue.

## Edge cases

Mark the invoice paid and check for null days until due and zero overdue days.

## Tests

See [invoice tabs](../../../../tests/feature/invoice_tabs_test.go) for the related workflow. Coverage of the exact example and boundary above has not been established.
