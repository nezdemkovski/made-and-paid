# DATE-08 · Invoice reminder eligibility and sent count

[Register](../../README.md) · [Shared / schedules](../../operations.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 25 December 2026

## Purpose

Select unpaid invoices at the configured reminder dates.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[reminderInvoices](../../../../actions/email_automation.go#L34)

## Formula and rounding

Sent invoices qualify for due reminders from today through today + N. Overdue reminders require an unpaid invoice due by today − M. Contact settings override company defaults. Skip German invoices for federal recipients at selection and again when a scheduled reminder becomes due. Proformas retain their existing rules. The sweep counts only messages that reached the sent state during this run.

## Expected calculation and worked example

On 10 May with three days of notice, a sent invoice due 13 May qualifies. A two-day overdue delay includes an open invoice due 8 May.

## Edge cases

A blocked federal reminder creates no email. A reminder awaiting an SMTP retry contributes zero to the sent count.

## Tests

[Email automation](../../../../tests/feature/email_automation_test.go) · [Federal recipients](../../../../tests/feature/german_delivery_test.go) · [SMTP retries](../../../../tests/feature/email_retries_test.go)
