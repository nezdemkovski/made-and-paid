# ACT-06 · Contact filter ranking

[Register](../../README.md) · [Shared / actions](../../actions.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Keep selected contacts visible while limiting the returned list.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[Contacts](../../../../actions/list_facets.go#L117), [missing contacts](../../../../actions/list_facets.go#L265)

## Formula and rounding

Group documents by non-null contact after removing the contact filter. Prioritize selected contacts without a search term, then order by descending count, name and ID. Show up to 100 and detect overflow. The full facet response appends selected company contacts missing from that page with a zero count.

## Expected calculation and worked example

With 101 qualifying contacts the first 100 fit and overflow is true.

## Edge cases

A selected company contact with no matches can be appended with zero.

## Tests

See [invoice facets](../../../../tests/feature/invoice_facets_test.go) for the related workflow. Coverage of the exact example and boundary above has not been established.
