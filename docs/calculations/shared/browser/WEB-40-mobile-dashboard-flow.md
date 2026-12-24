# WEB-40 · Mobile dashboard flow

[Register](../../README.md) · [Shared / browser](../../frontend.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Stack widgets in a stable order on narrow screens.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[dashboard-grid.tsx:42](../../../../resources/js/features/dashboard/components/dashboard-grid.tsx#L42), [dashboard-grid.tsx:65](../../../../resources/js/features/dashboard/components/dashboard-grid.tsx#L65), [layout-editor.tsx:59](../../../../resources/js/features/dashboard/components/layout-editor.tsx#L59)

## Formula and rounding

Below 820 px stack one column using cumulative mobile rows. Otherwise use two columns. Rows are 64 px with 16 px gaps. Mobile reorder sorts by y and reflows. Keyboard movement checks index bounds and labels slots starting at one.

## Expected calculation and worked example

At 819 px the grid has one column. Two rows of 64 px and their 16 px gap span 144 px.

## Edge cases

Check the layout at exactly 820 px.

## Tests

Related workflow: [dashboard-widgets.spec.ts](../../../../tests/e2e/tests/dashboard-widgets.spec.ts). Coverage of the exact example and boundary above has not been established.
