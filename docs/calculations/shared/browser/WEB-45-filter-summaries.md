# WEB-45 · Filter summaries

[Register](../../README.md) · [Shared / browser](../../frontend.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Show a compact description of active filters.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[list-filter-bar.tsx:90](../../../../resources/js/features/lists/components/list-filter-bar.tsx#L90), [list-filter-bar.tsx:94](../../../../resources/js/features/lists/components/list-filter-bar.tsx#L94), [list-filters.ts:10](../../../../resources/js/lib/list-filters.ts#L10), [activity-header.tsx:34](../../../../resources/js/features/activity/components/activity-header.tsx#L34)

## Formula and rounding

Show up to two filter names, otherwise show the first and +N where N = length − 1. Missing facets count as zero. Ignore sort, order and focus when detecting filters. Drop null, undefined, empty strings, empty arrays and zero-valued ID fields.

## Expected calculation and worked example

Selecting Alpha, Beta and Gamma shows Alpha and +2.

## Edge cases

Check a query containing only sort, order and focus.

## Tests

Related scenarios: [test](../../../../tests/e2e/tests/search.spec.ts#L26).
