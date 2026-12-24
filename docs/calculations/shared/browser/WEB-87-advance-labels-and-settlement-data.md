# WEB-87 · Advance labels and settlement data

[Register](../../README.md) · [Shared / browser](../../frontend.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Identify advance sources and avoid unrelated settlement fields.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[invoice-values.ts:38](../../../../resources/js/features/invoices/lib/invoice-values.ts#L38), [invoice-values.ts:12](../../../../resources/js/features/invoices/lib/invoice-values.ts#L12)

## Formula and rounding

An advance without VAT rows gets the proforma label, otherwise show the tax document date and optional reference. Submit selected tax document IDs only for a settlement.

## Expected calculation and worked example

An advance with no VAT rows gets the pro forma label. With settlement mode off, the request omits selected tax document IDs.

## Edge cases

Switch out of settlement mode after choosing two tax documents.

## Tests

Related workflow: [proforma.spec.ts](../../../../tests/e2e/tests/proforma.spec.ts). Coverage of the exact example and boundary above has not been established.
