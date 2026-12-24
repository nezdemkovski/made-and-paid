# REP-39 · Bulk selection total

[Register](../../README.md) · [Shared / reports](../../reports.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Sum only selected issued documents within the active company.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[SelectionQuery.Rules](../../../../actions/document_list_query.go#L131), [selectionOf](../../../../actions/document_list_query.go#L135)

## Formula and rounding

The selection request allows up to 500 IDs. The SQL IN filter counts each matching row once even when IDs repeat. Selection by ID counts issued documents in the current company and sums total_local. An empty selection gives zero.

## Expected calculation and worked example

A selection containing two issued invoices of 100 and 250 plus a draft of 90 gives two eligible records and a total of 350.

## Edge cases

Check an empty set and an ID belonging to another company.

## Tests

See [bulk](../../../../tests/feature/bulk_test.go) for the related workflow. Coverage of the exact example and boundary above has not been established.
