# WEB-42 · Shortcut ordering and limits

[Register](../../README.md) · [Shared / browser](../../frontend.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Keep the dashboard shortcut list manageable and accessible.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[quick-link-editor.tsx:84](../../../../resources/js/features/dashboard/components/quick-link-editor.tsx#L84), [quick-link-editor.tsx:101](../../../../resources/js/features/dashboard/components/quick-link-editor.tsx#L101), [quick-link-editor.tsx:143](../../../../resources/js/features/dashboard/components/quick-link-editor.tsx#L143), [quick-link-editor.tsx:200](../../../../resources/js/features/dashboard/components/quick-link-editor.tsx#L200), [quick-actions.tsx:13](../../../../resources/js/features/dashboard/components/quick-actions.tsx#L13), [use-link-catalog.tsx:17](../../../../resources/js/features/dashboard/lib/use-link-catalog.tsx#L17)

## Formula and rounding

Sort dragged shortcuts by y or move by one via arrow keys. Limit to 20 entries, URL length 2,048 and label 80. Deduplicate catalog paths and exclude dashboard. Filter by access before switching layout above four links.

## Expected calculation and worked example

Five visible shortcuts use the layout for more than four links. Hiding one leaves four in the smaller layout.

## Edge cases

Attempt to add a twenty-first shortcut.

## Tests

Related workflow: [dashboard-links.spec.ts](../../../../tests/e2e/tests/dashboard-links.spec.ts). Coverage of the exact example and boundary above has not been established.
