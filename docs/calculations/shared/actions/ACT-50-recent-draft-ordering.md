# ACT-50 · Recent draft ordering

[Register](../../README.md) · [Shared / actions](../../actions.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Show the latest four drafts across invoices and quotes.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[RecentDraftsOf](../../../../actions/drafts.go#L63)

## Formula and rounding

The recent draft list takes up to four invoices and four estimates ordered by descending update time and ID per type. Merge by descending saved time, retaining invoices first on ties, then keep at most four overall.

## Expected calculation and worked example

Three invoice drafts and three quote drafts yield at most four combined entries.

## Edge cases

An invoice precedes a quote with the same save time.

## Tests

See [drafts](../../../../tests/feature/drafts_test.go) for the related workflow. Coverage of the exact example and boundary above has not been established.
