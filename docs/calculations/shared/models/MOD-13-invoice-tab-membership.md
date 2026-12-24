# MOD-13 · Invoice tab membership

[Register](../../README.md) · [Shared / models](../../backend.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Keep converted proformas out of the default list.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[InvoiceFilter.Condition](../../../../models/invoice.go#L391)

## Formula and rounding

The all-invoices filter excludes drafts and proformas referenced by a nondeleted invoice of the same account. That subquery does not test the referencing invoice's draft or cancellation status. The cancelled tab includes uncollectible invoices.

## Expected calculation and worked example

A proforma and its single nondeleted final invoice leave only the final invoice in the default list.

## Edge cases

A deleted final invoice does not suppress its proforma.

## Tests

Related scenarios: [tab tests](../../../../tests/feature/invoice_tabs_test.go).
