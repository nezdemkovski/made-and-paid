# ACT-03 · Contact merge impact

[Register](../../README.md) · [Shared / actions](../../actions.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Show the records attached to each contact before a merge.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[withDocumentCounts](../../../../actions/contact_merges.go#L49)

## Formula and rounding

Merge preview counts undeleted invoices and expenses per contact, including drafts. Count linked recurring invoice generators even if inactive.

## Expected calculation and worked example

One draft invoice, one live expense and an inactive recurring generator contribute one to each category.

## Edge cases

A deleted invoice contributes zero.

## Tests

See [contact merges](../../../../tests/feature/contact_merges_test.go) for the related workflow. Coverage of the exact example and boundary above has not been established.
