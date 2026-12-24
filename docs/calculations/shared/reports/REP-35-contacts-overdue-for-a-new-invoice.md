# REP-35 · Contacts overdue for a new invoice

[Register](../../README.md) · [Shared / reports](../../reports.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Identify contacts whose normal invoicing interval has passed.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[latelyUninvoicedQuery](../../../../actions/contact_overviews.go#L35)

## Formula and rounding

Look back two years excluding the start date through today. An unarchived contact needs at least two non-cancelled ordinary invoices spanning different dates. Days since last must exceed 1.5 × (last date − first date)/(N−1). Round interval only for display and mean subtotal_local to currency precision.

## Expected calculation and worked example

Invoices on 1 and 11 January for 100 and 200 imply a ten-day interval and 150 mean subtotal. On 27 January, 16 days exceed the 15-day cutoff.

## Edge cases

Check exactly 15 elapsed days and repeated invoices on one date.

## Tests

See [contact overview](../../../../tests/feature/contact_overview_test.go) for the related workflow. Coverage of the exact example and boundary above has not been established.
