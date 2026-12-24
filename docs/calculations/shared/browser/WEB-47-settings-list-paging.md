# WEB-47 · Settings list paging

[Register](../../README.md) · [Shared / browser](../../frontend.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Keep the selected item visible as filters change.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[settings-list.tsx:43](../../../../resources/js/features/settings/components/settings-list.tsx#L43), [settings-list.tsx:61](../../../../resources/js/features/settings/components/settings-list.tsx#L61), [settings-split.tsx:85](../../../../resources/js/features/settings/components/settings-split.tsx#L85)

## Formula and rounding

Settings lists default to six rows or ten in a split pane. Initial page = floor(max(0, selected index) / page size). Clamp page to filtered bounds using ceil(total / size) pages. Announce start + 1 through min(start + size, total).

## Expected calculation and worked example

At six rows per page, index 8 opens zero-based page 1. With ten items it shows rows 7–10.

## Edge cases

Filter the list down to one result from a later page.

## Tests

Related scenarios: [test](../../../../tests/e2e/tests/integrations.spec.ts#L310).
