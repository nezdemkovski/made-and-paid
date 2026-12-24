# ACT-98 · Inventory item and movement form limits

[Register](../../README.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 24 December 2026 against the working tree

## Purpose

Limit item descriptions, price lists and movement notes.

## Legal basis

The application sets these limits for this workflow. No statutory threshold applies to this product choice.

## Current implementation

[inventory.go](../../../../actions/inventory.go#L106) · [inventory.go](../../../../actions/inventory.go#L144) · [inventory_move_changes.go](../../../../actions/inventory_move_changes.go#L32) · [inventory_moves.go](../../../../actions/inventory_moves.go#L85) · [inventory_moves.go](../../../../actions/inventory_moves.go#L118)

## Formula and rounding

Allow 1,000 characters for the item name, 255 each for SKU and article number and 50 for the unit name. Allow at most 20 retail prices per item. Item and movement private notes each allow 5,000 characters.

## Expected calculation and worked example

An item with 20 retail prices passes the count check. A 21st price exceeds it.

## Edge cases

Stock items also require an SKU. A short SKU still has to meet uniqueness checks.

## Tests

[inventory_test.go](../../../../tests/feature/inventory_test.go) · [api_inventory_test.go](../../../../tests/feature/api_inventory_test.go)

These tests exercise related workflows. Direct coverage of each boundary has not been established.
