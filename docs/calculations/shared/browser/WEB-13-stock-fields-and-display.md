# WEB-13 · Stock fields and display

[Register](../../README.md) · [Shared / browser](../../frontend.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Keep opening stock separate from later movements.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[item-form.tsx:89](../../../../resources/js/features/inventory/components/item-form.tsx#L89), [inventory-picker.tsx:81](../../../../resources/js/features/inventory/components/inventory-picker.tsx#L81), [Index.tsx:149](../../../../resources/js/pages/Inventory/Index.tsx#L149), [Show.tsx:148](../../../../resources/js/pages/Inventory/Show.tsx#L148), [moves-table.tsx:51](../../../../resources/js/features/inventory/components/moves-table.tsx#L51), [Index.tsx:145](../../../../resources/js/pages/InventoryMoves/Index.tsx#L145)

## Formula and rounding

Initial quantity is for new stock items only. Exclude blank alternative prices. Render up to three decimal places for quantities, five for unit prices and one for margins. Hide zero movement totals. A minus prefix determines movement tone.

## Expected calculation and worked example

Editing existing stock omits the initial quantity. A movement of 1.234 units displays three fractional digits.

## Edge cases

Check blank alternative prices and a zero movement total.

## Tests

Related scenarios: [test](../../../../tests/e2e/tests/currency-precision.spec.ts#L80).
