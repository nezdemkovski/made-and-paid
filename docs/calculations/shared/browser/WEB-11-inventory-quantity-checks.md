# WEB-11 · Inventory quantity checks

[Register](../../README.md) · [Shared / browser](../../frontend.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 24 December 2026

## Purpose

Prevent stock movements with zero quantity.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[Exact decimal predicates](../../../../resources/js/lib/amount.ts) · [inventory.ts:12](../../../../resources/js/features/inventory/lib/inventory.ts#L12), [move-form.tsx:257](../../../../resources/js/features/inventory/components/move-form.tsx#L257), [Create.tsx:125](../../../../resources/js/pages/InventoryBatches/Create.tsx#L125)

## Formula and rounding

Inventory amount inputs use up to six places, with a currency minimum or two places. Blank becomes null. The zero pattern accepts optional minus, zeros and an optional all-zero fraction. Single moves block zero and batches require at least one line and no zero quantities.

## Expected calculation and worked example

A batch containing 3 and “-0.00” cannot be submitted because one quantity is zero.

## Edge cases

Try an empty batch and a negative nonzero value.

## Tests

Related workflow: [inventory.spec.ts](../../../../tests/e2e/tests/inventory.spec.ts). Coverage of the exact example and boundary above has not been established.
