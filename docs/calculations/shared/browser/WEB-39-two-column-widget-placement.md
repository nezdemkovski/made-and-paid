# WEB-39 · Two-column widget placement

[Register](../../README.md) · [Shared / browser](../../frontend.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Pack dashboard widgets without leaving an avoidable column gap.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[grid.ts:34](../../../../resources/js/features/dashboard/lib/grid.ts#L34), [grid.ts:58](../../../../resources/js/features/dashboard/lib/grid.ts#L58), [grid.ts:77](../../../../resources/js/features/dashboard/lib/grid.ts#L77)

## Formula and rounding

Place single-column widgets on the shorter column with ties left. Full width starts at the taller bottom and updates both heights. Bottom = max(y + height, 0). Compact saved cells into two columns and sort by y then x. Missing cells trigger sequential placement.

## Expected calculation and worked example

With column bottoms at rows 5 and 3, a one-column widget of height 2 starts on the right at row 3. Both bottoms then equal 5.

## Edge cases

Check equal column heights before adding a full-width widget.

## Tests

Related workflow: [dashboard-resize.spec.ts](../../../../tests/e2e/tests/dashboard-resize.spec.ts). Coverage of the exact example and boundary above has not been established.
