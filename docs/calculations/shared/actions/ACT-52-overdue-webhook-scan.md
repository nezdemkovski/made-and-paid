# ACT-52 · Overdue webhook scan

[Register](../../README.md) · [Shared / actions](../../actions.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Catch newly overdue documents without including today's due items.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[scanOverdueWebhooks](../../../../actions/overdue_webhooks.go#L14)

## Formula and rounding

For overdue webhooks scan due dates from the last scan day inclusive to today exclusive. If never scanned, start on the webhook’s last update day in company time. Include live open or sent invoices and live open expenses.

## Expected calculation and worked example

A scan on the 8th after the 5th examines due dates 5, 6 and 7.

## Edge cases

On first use the start comes from the webhook update date.

## Tests

See [webhooks](../../../../tests/feature/webhooks_test.go) for the related workflow. Coverage of the exact example and boundary above has not been established.
