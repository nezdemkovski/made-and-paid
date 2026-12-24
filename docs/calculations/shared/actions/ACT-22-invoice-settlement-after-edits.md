# ACT-22 · Invoice settlement after edits

[Register](../../README.md) · [Shared / actions](../../actions.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Keep paid status consistent with the revised amount owed.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[invoice update](../../../../actions/invoices.go#L162)

## Formula and rounding

After an invoice edit, reopen a paid invoice and clear its paid date if payments no longer cover the new payable. For changed payable on unpaid, paid or cancelled records, rebuild the date only for nonzero covered payments and preserve cancelled status.

## Expected calculation and worked example

A paid invoice with 100 received and a revised payable of 120 reopens with no paid date.

## Edge cases

A cancelled document must stay cancelled.

## Tests

See [document update integrity](../../../../tests/feature/document_update_integrity_test.go) for the related workflow. Coverage of the exact example and boundary above has not been established.
