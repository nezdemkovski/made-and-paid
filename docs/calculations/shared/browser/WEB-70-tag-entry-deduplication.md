# WEB-70 · Tag entry deduplication

[Register](../../README.md) · [Shared / browser](../../frontend.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Avoid adding repeated tags when pasting a list.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[tags.ts:27](../../../../resources/js/features/tags/lib/tags.ts#L27), [tag-picker.tsx:40](../../../../resources/js/features/tags/components/tag-picker.tsx#L40), [Index.tsx:152](../../../../resources/js/pages/Tags/Index.tsx#L152)

## Formula and rounding

Split comma-separated tags, trim, skip blanks and existing case-insensitive matches. Within the new batch drop exact duplicates. The default color cycles by tag index modulo palette length.

## Expected calculation and worked example

With existing “Sales”, entering “sales, New, New” adds only one “New”.

## Edge cases

Check different capitalization within a single new batch.

## Tests

Related workflow: [tags.spec.ts](../../../../tests/e2e/tests/tags.spec.ts). Coverage of the exact example and boundary above has not been established.
