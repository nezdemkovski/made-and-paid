# ACT-76 · Document address override limits

[Register](../../README.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 24 December 2026 against `8e85d69`

## Purpose

Bound the address snapshot attached to one document.

## Legal basis

This is an application limit.

## Current implementation

[documents.go](../../../../actions/documents.go)

## Formula and rounding

For supplied fields, allow up to 255 characters each for name, street and city, and 32 for the postal code. The country must have exactly two characters after the uppercase transformation.

## Expected calculation and worked example

A 32-character postal code reaches the field cap. A 33rd character fails even if the street is empty.

## Edge cases

Omitted fields preserve the snapshot. Changing country can reassign identifier types. The override does not edit the contact record.

## Tests

[api_document_attachments_test.go](../../../../tests/feature/api_document_attachments_test.go)

TestDocumentClientAddressPrintsWithoutChangingTheContact checks snapshot isolation, not every length limit.
