# REP-59 · Imported stock creation and blank price cells

[Register](../../README.md) · [Shared / inventory](../../reports.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Distinguish a missing imported quantity from an explicit zero and preserve price update semantics.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[parseInventoryRecord](../../../../actions/inventory_exchange.go#L159), [ImportInventory](../../../../actions/inventory_exchange.go#L205), [saveInventoryRows](../../../../actions/inventory_exchange.go#L272)

## Formula and rounding

For new items a blank quantity creates a price-list entry. Any numeric quantity requires a SKU and creates stock. Only nonzero stock creates an opening movement at purchase price or zero. New missing retail prices default to zero. On updates, a blank native retail cell leaves the price intact while an explicitly blank native purchase cell clears it. Missing columns leave existing values intact.

## Expected calculation and worked example

A new named item with SKU A and quantity 0 becomes stock with no opening movement. SKU B with quantity 3 and purchase price 4 starts with 3 units at 4. A new named row without quantity becomes a price-list entry.

## Edge cases

A quantity supplied for an existing price-list SKU fails import validation, even when it is zero. Duplicate nonempty SKUs also fail.

## Tests

Related scenarios in [exchange](../../../../tests/feature/exchange_test.go#L128), [exchange](../../../../tests/feature/exchange_test.go#L150). Exact boundary coverage has not been established.
