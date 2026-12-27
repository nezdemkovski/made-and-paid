# REP-58 · Inventory CSV and dated stocktake quantities

[Register](../../README.md) · [Shared / inventory](../../reports.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Explain why an export and a stocktake can show different quantities for the same item.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[stockLevelsOn](../../../../actions/inventory_exchange.go#L39), [plainNumber](../../../../actions/inventory_exchange.go#L54), [InventoryCSV](../../../../actions/inventory_exchange.go#L65), [InventoryStocktake](../../../../actions/inventory_exchange.go#L102)

## Formula and rounding

CSV export selects unarchived items by optional kind, sums movements without a date cutoff and leaves quantity blank for price-list entries. A dated stocktake selects active stock items and includes movements through the chosen day. Missing stock totals are zero. Strip trailing fractional zeros and the trailing decimal point without rounding.

## Expected calculation and worked example

A receipt of 5.000 on 1 March and issue of 2.000 on 3 March give CSV quantity 3 and stocktake quantity 5 as of 2 March.

## Edge cases

A future movement already in the database affects the undated CSV. A stock item with no movements exports zero, distinct from a blank price-list quantity.

## Tests

Related scenarios in [exchange](../../../../tests/feature/exchange_test.go#L151). Exact boundary coverage has not been established.
