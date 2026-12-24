# ACT-56 · Trash and webhook retention

[Register](../../README.md) · [Shared / actions](../../actions.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Use separate retention clocks for documents and deliveries.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[trash](../../../../actions/trash.go#L34), [webhooks](../../../../actions/webhooks.go#L421)

## Formula and rounding

Purge trashed invoices, estimates and expenses at 120 × 24 hours since deletion or later. Separately purge delivered or failed webhook records at 60 × 24 hours since creation or later.

## Expected calculation and worked example

A 120-day-old trashed invoice and a 60-day-old failed delivery qualify for removal.

## Edge cases

A pending webhook is outside the terminal status filter.

## Tests

See [trash](../../../../tests/feature/trash_test.go) for the related workflow. Coverage of the exact example and boundary above has not been established.
