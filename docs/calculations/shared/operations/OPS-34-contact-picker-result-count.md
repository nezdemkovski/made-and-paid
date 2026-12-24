# OPS-34 · Contact picker result count

[Register](../../README.md) · [Request and storage limits](../../backend.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 24 December 2026

## Purpose

Bound the number of matches while keeping the selected contact available.

## Legal basis

This is an application rule.

## Current implementation

[document_forms.go](../../../../actions/document_forms.go)

## Formula and rounding

Page the first 20 unarchived matches for the current company and allowed types, sorted by lowercased name and ID. Prepend the selected contact from the same company if it is missing. Return the original page overflow flag.

## Expected calculation and worked example

Twenty matches plus a different selected contact can yield 21 rows. Exactly 20 matches leave the overflow flag false even in that case.

## Edge cases

A selected ID already present adds nothing. The extra lookup is company-scoped and does not repeat the search filters. More than 20 matches set the overflow flag regardless of the selected ID.

## Tests

[document_forms_test.go](../../../../tests/feature/document_forms_test.go)

TestTheContactPickerSearchesTheFirstTwentyCustomersOrSuppliers checks the result cap, selected row, type filtering and company boundary.
