# WEB-38 · Widget size selection

[Register](../../README.md) · [Shared / browser](../../frontend.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Choose a supported size for a resized widget.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[grid.ts:13](../../../../resources/js/features/dashboard/lib/grid.ts#L13), [grid.ts:21](../../../../resources/js/features/dashboard/lib/grid.ts#L21), [dashboard-grid.tsx:53](../../../../resources/js/features/dashboard/components/dashboard-grid.tsx#L53)

## Formula and rounding

Pick the size with nearest width, then nearest height, keeping earlier ties. Default large for unpaid and drafts, small for tasks and bank balances, medium otherwise.

## Expected calculation and worked example

Given 1×2, 1×4 and 2×3 options, resizing to 1×4 selects the second option.

## Edge cases

Try two options equally distant in both dimensions.

## Tests

Related scenarios: [test](../../../../tests/e2e/tests/dashboard-resize.spec.ts#L5).
