# DATE-08 · Invoice reminder eligibility

[Register](../../README.md) · [Shared / schedules](../../operations.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Select unpaid invoices at the configured reminder dates.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[reminderInvoices](../../../../actions/email_automation.go#L34)

## Formula and rounding

Sent invoices qualify for due reminders from today through today + N. Overdue reminders require an unpaid invoice due by today − M. Contact settings override company defaults.

## Expected calculation and worked example

On 10 May with three days of notice, a sent invoice due 13 May qualifies. A two-day overdue delay includes an open invoice due 8 May.

## Edge cases

Check a contact that explicitly disables the company’s reminder setting.

## Tests

See [email automation](../../../../tests/feature/email_automation_test.go) for the related workflow. Coverage of the exact example and boundary above has not been established.
