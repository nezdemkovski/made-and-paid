# DATE-01 · Document due dates

[Register](../../README.md) · [Shared / schedules](../../operations.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Calculate the payment deadline from the individual issue date.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[invoice](../../../../actions/invoice_build.go#L100), [recurrence](../../../../actions/generators.go#L456), [expense](../../../../actions/expense_generators.go#L352)

## Formula and rounding

Payment due date = issue date + calendar days. Recurring documents use the individual occurrence date. See [DOC-20](../documents/DOC-20-due-and-expiry-dates.md) for overrides.

## Expected calculation and worked example

An occurrence issued on 28 December 2026 with a seven-day term is due on 4 January 2027.

## Edge cases

Check a zero-day term and an explicit due date.

## Tests

See [invoices](../../../../tests/feature/invoices_test.go) for the related workflow. Coverage of the exact example and boundary above has not been established.
