# ACT-04 · Document facet counts

[Register](../../README.md) · [Shared / actions](../../actions.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Show how many results each alternative filter would return.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[matches](../../../../actions/list_facets.go#L160), [All](../../../../actions/list_facets.go#L209)

## Formula and rounding

For each document facet remove only that facet’s active filter. Keep the list scope, other filters and search. Count non-null values by currency, country and, when available, document type and payment method. Count each status separately, retaining zeros.

## Expected calculation and worked example

A EUR search with two EUR and one USD matches across currencies shows EUR 2 and USD 1 in the currency facet.

## Edge cases

Keep the search term when clearing the facet.

## Tests

See [invoice facets](../../../../tests/feature/invoice_facets_test.go) for the related workflow. Coverage of the exact example and boundary above has not been established.
