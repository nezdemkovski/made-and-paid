# DOC-38 · Document previews and import comparison

[Register](../../README.md) · [Shared / documents](../../documents.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Show calculated figures before saving and flag differences from imported amounts.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[InvoicePreviewOf](../../../../actions/document_previews.go#L52), [Mismatch](../../../../actions/document_previews.go#L100)

## Formula and rounding

Previews reuse document builders. Invoices and estimates become unnumbered drafts. Line amounts use the entered line’s Amount. Expense ISDOC mismatch compares currency and any supplied total or VAT with no tolerance.

## Expected calculation and worked example

An ISDOC expense with declared total 121.01 and preview total 121.00 flags a mismatch even if VAT agrees.

## Edge cases

Check that an absent declared total alone does not trigger a mismatch.

## Tests

Related scenarios: [test](../../../../tests/feature/estimates_test.go#L237).
