# ACT-05 · Document tag counts

[Register](../../README.md) · [Shared / actions](../../actions.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Count matching documents for each available tag.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[tag facet](../../../../actions/list_facets.go#L243)

## Formula and rounding

Count each matching document-to-tag link after removing the tag filter. A document can contribute to multiple tag counts, unlike [REP-13](../reports/REP-13-primary-report-tag.md).

## Expected calculation and worked example

A single invoice tagged Design and Support contributes one to both buckets.

## Edge cases

Summing buckets can exceed the number of documents.

## Tests

See [invoice facets](../../../../tests/feature/invoice_facets_test.go) for the related workflow. Coverage of the exact example and boundary above has not been established.
