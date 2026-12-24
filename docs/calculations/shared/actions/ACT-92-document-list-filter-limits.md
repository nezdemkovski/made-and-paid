# ACT-92 · Document list filter limits

[Register](../../README.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 24 December 2026 against the working tree

## Purpose

Bound each selection submitted to a document list.

## Legal basis

The application sets these limits for this workflow. No statutory threshold applies to this product choice.

## Current implementation

[document_list_query.go](../../../../actions/document_list_query.go#L43) · [document_list_query.go](../../../../actions/document_list_query.go#L132)

## Formula and rounding

Accept up to 50 contact IDs, 50 tag IDs and 50 country codes, each code of length two. Statuses and document types each allow ten entries of up to 20 characters. The selected list accepts up to 500 IDs.

## Expected calculation and worked example

Thirty contact IDs and thirty tag IDs pass because the limits apply independently.

## Edge cases

One status of length 21 fails even when the status list has only one entry. Bulk execution has separate requirements.

## Tests

[invoice_filters_test.go](../../../../tests/feature/invoice_filters_test.go) · [list_filters_test.go](../../../../tests/feature/list_filters_test.go)

These tests exercise related workflows. Direct coverage of each boundary has not been established.
