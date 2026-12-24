# REP-51 · Opening stock movement

[Register](../../README.md) · [Shared / inventory](../../reports.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Seed a new stock item with its initial quantity and unit cost.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[InventoryItemForm](../../../../actions/inventory.go#L577), [StoreInventoryItem](../../../../actions/inventory.go#L290)

## Formula and rounding

Only stock items with nonzero initial quantity get an opening movement. Use company today, the entered signed quantity and the stored local purchase price or zero. Check the resulting stock against the item’s negative stock policy. The opening movement stores a unit price without multiplying it by the quantity.

## Expected calculation and worked example

Entering 4 units at a purchase price of 7.50 creates one opening movement for 4 at 7.50, giving an opening cost of 30.

## Edge cases

Zero starting quantity creates no movement. Stock creation through the form requires a purchase price. The zero fallback applies only if the writer receives a missing purchase price directly.

## Tests

Related scenarios in [inventory](../../../../tests/feature/inventory_test.go#L102). Exact boundary coverage has not been established.
