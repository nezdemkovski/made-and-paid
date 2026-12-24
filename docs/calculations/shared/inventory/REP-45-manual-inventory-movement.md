# REP-45 · Manual inventory movement

[Register](../../README.md) · [Shared / inventory](../../reports.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Convert entered movement direction and price into stock units and local values.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[moveValues](../../../../actions/inventory_moves.go#L203), [InventoryLocalPriceOf](../../../../actions/inventory_moves.go#L49)

## Formula and rounding

Manual issues negate quantity. Missing prices default to retail on issue and purchase price or zero on receipt. Foreign movements require both prices. Suggested local price = price × rate on the selected day to five decimals.

## Expected calculation and worked example

An outgoing movement of three units at EUR 4.20 and rate 25 suggests a local unit price of 105 and records quantity −3.

## Edge cases

Check a foreign movement missing its local price.

## Tests

Related scenarios include [foreign prices](../../../../tests/feature/inventory_test.go#L567) and [editable local price](../../../../tests/feature/inventory_test.go#L592).
