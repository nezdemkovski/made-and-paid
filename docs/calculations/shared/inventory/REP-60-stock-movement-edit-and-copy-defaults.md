# REP-60 · Stock movement edit and copy defaults

[Register](../../README.md) · [Shared / inventory](../../reports.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Reconstruct the original quantity, direction and currency pair for a manual movement.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[InventoryMoveValuesOf](../../../../actions/inventory_moves.go#L381), [inventoryMoveFormOf](../../../../actions/inventory_moves.go#L424)

## Formula and rounding

Use the absolute stored quantity and derive direction from the movement. For foreign movements, restore the currency price as entered price and the local stored price as native price. Set the direction’s own price to these values. Editing clears the opposite price and retains the movement date. Copying keeps today and the opposite catalogue default.

## Expected calculation and worked example

A stored issue of −2.5 at EUR 4 and CZK 100 dated 3 May opens for editing as an issue of 2.5, EUR 4 and native 100 on 3 May. Copying on 8 May starts on 8 May.

## Edge cases

A local movement uses the stored local price directly with no native override. A fresh movement defaults to a receipt.

## Tests

Related scenarios in [inventory](../../../../tests/feature/inventory_test.go#L230). Exact boundary coverage has not been established.
