# REP-33 · Contact revenue and spending history

[Register](../../README.md) · [Shared / reports](../../reports.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 24 December 2026 against the working tree

## Purpose

Show monthly, annual and lifetime business totals for a contact.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[ContactOverviewOf](../../../../actions/contact_details.go#L102)

## Formula and rounding

Use expenses for supplier contacts and non-cancelled ordinary invoices and signed corrections for others. A correction belongs to its own issue month. The payment delay sample still uses ordinary invoices alone. By issue date, show monthly subtotal_local, annual and lifetime sums of subtotal_local and total_local, plus lifetime document count.

## Expected calculation and worked example

A customer with one 2025 invoice of 100 net and one 2026 invoice of 200 net, both at 21% VAT, has 2026 net 200 and lifetime net 300, gross 363 and count two.

## Edge cases

Check a supplier contact where the history uses expenses instead.

## Tests

[A credit of 30 reduces monthly and annual sales of 1,000 to 970](../../../../tests/feature/contact_details_test.go#L113).

See [contact overview](../../../../tests/feature/contact_overview_test.go) for the related workflow. Coverage of the exact example and boundary above has not been established.
