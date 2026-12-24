# WEB-52 · Preview and autosave delays

[Register](../../README.md) · [Shared / browser](../../frontend.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Avoid duplicate requests during rapid edits.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[use-debounced.ts:4](../../../../resources/js/lib/use-debounced.ts#L4), [lookups.ts:58](../../../../resources/js/lib/lookups.ts#L58), [list-search.tsx:27](../../../../resources/js/features/lists/components/list-search.tsx#L27), [preview.ts:48](../../../../resources/js/features/documents/lib/preview.ts#L48), [invoice-preview.tsx:31](../../../../resources/js/features/appearance/components/invoice-preview.tsx#L31), [use-autosave.ts:14](../../../../resources/js/features/drafts/hooks/use-autosave.ts#L14)

## Formula and rounding

Default debounce is 250 ms for inputs, 300 ms for lookups and document preview, 180 ms for appearance preview and 1,500 ms for autosave. Autosave serializes changed snapshots and reuses the pending key for retry.

## Expected calculation and worked example

For changes at 0 and 100 ms, a 300 ms debounced preview runs at 400 ms after the first change.

## Edge cases

Retry a failed autosave and check that its pending key is reused.

## Tests

Related workflow: [drafts.spec.ts](../../../../tests/e2e/tests/drafts.spec.ts). Coverage of the exact example and boundary above has not been established.
