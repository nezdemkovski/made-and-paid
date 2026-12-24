# ACT-71 · Inventory movement calendar filters

[Register](../../README.md) · [Shared / actions](../../actions.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Select movements by the calendar components of their movement date.

## Legal basis

These are application input and selection rules. They establish no statutory requirement.

## Current implementation

[InventoryMoveListQuery.Rules](../../../../actions/inventory_api.go#L35), [year bounds](../../../../models/account.go#L106) and [InventoryMovesOf](../../../../actions/inventory_api.go#L72).

## Formula and rounding

The form bounds are 1990 through 2100 for year and 1 through 12 for month. The query adds each predicate independently when its value is nonzero. If both are supplied, both must match moved_on. No rounding applies.

## Expected calculation and worked example

Three movements dated December 2026 and none in November yield three rows for year 2026 and month 12, and zero for year 2026 and month 11.

## Edge cases

A month alone can match multiple years. The query uses zero to skip a predicate internally. This does not establish how the request validator handles an explicitly submitted zero.

## Tests

[Movement list by year and month](../../../../tests/feature/api_inventory_test.go#L132) exercises combined filters. Month alone and the year endpoints remain unchecked by this scenario.
