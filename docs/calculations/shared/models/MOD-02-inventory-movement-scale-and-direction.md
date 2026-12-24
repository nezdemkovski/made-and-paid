# MOD-02 · Inventory movement scale and direction

[Register](../../README.md) · [Shared / models](../../backend.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Determine whether a movement adds or removes stock.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[Storage](../../../../database/migrations/schema_inventory.go#L20), [precision](../../../../database/migrations/2026_12_11_000001_create_schema.go#L15), [Direction](../../../../models/inventory.go#L174)

## Formula and rounding

Quantity, low and high stock bounds use numeric(14,3). Movement price uses numeric(16,5). A strictly negative movement is outbound. The direction function classifies zero as inbound regardless of whether a writer allows it.

## Expected calculation and worked example

A quantity of −1.125 is outbound and fits three fractional places.

## Edge cases

The direction helper classifies zero as inbound.

## Tests

Related workflow: [inventory_test.go](../../../../tests/feature/inventory_test.go). Coverage of the exact example and boundary above has not been established.
