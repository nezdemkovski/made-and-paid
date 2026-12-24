# MOD-12 · Invoice payment and due flags

[Register](../../README.md) · [Shared / models](../../backend.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Determine the status indicators displayed for a bill.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[Unpaid](../../../../models/invoice.go#L263), [ReopenedStatus](../../../../models/invoice.go#L292), [View](../../../../models/invoice.go#L352)

## Formula and rounding

An invoice is unpaid when open or sent and not a draft. Partial payment additionally requires a positive paid amount. A due date is custom if it differs from issue date plus stored days. Reopening restores sent status only when a sent timestamp exists.

## Expected calculation and worked example

An open invoice issued April 1 with a ten-day term and due April 12 is custom by one day.

## Edge cases

A draft cannot count as unpaid.

## Tests

Related workflow: [api_document_changes_test.go](../../../../tests/feature/api_document_changes_test.go#L44). Coverage of the exact example and boundary above has not been established.
