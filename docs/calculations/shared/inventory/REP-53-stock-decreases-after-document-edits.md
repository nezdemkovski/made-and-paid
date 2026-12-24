# REP-53 · Stock decreases after document edits

[Register](../../README.md) · [Shared / inventory](../../reports.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Identify which items need a negative stock check after replacing document movements.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[syncStockMoves](../../../../actions/inventory_moves.go#L615), [stockLevels](../../../../actions/inventory.go#L495), [assertNotBelowZero](../../../../actions/inventory.go#L508)

## Formula and rounding

Collect item IDs from old and desired movements. For each item, sum all signed quantities before and after synchronisation, treating an empty sum as zero. Check only items where the new sum is strictly smaller. A protected negative total rejects the change. Compare decimal quantities without rounding.

## Expected calculation and worked example

Replacing an invoice issue of 2 units of A with 3 units of B changes balances from A = 4 and B = 2 to A = 6 and B = −1. Only B enters the check and blocks the edit if protected.

## Edge cases

Removing the final receipt leaves zero and still triggers the decrease check. A price-only change leaves quantity unchanged.

## Tests

Related scenarios in [inventory](../../../../tests/feature/inventory_test.go#L366). Exact boundary coverage has not been established.
