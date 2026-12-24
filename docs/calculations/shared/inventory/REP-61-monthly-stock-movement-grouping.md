# REP-61 · Monthly stock movement grouping

[Register](../../README.md) · [Shared / inventory](../../reports.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 24 December 2026 against `c569ad6` · [Refactor review](../../reviews.md#financial-calculation-refactor--24-december-2026)

## Purpose

Show the movement count and signed volumes for each item active in a selected month.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[InventoryMovesOverviewOf](../../../../actions/inventory_moves.go#L441), [Value](../../../../support/tax/inventory/inventory.go#L56)

## Formula and rounding

Default missing month and year independently to company today. Include the first day through the day before next month. Only items with movement rows in this interval appear. Count rows for each item, sum positive quantities as received and retain the sign on issues. Use the full history through month end when determining movement margins.

## Expected calculation and worked example

With an opening receipt of 10 in January, a receipt of 3 and two issues of 2 in February, February shows 3 movements, 3 received and −4 issued. January still informs the average cost.

## Edge cases

An item with a carried balance and no movement in February has no February row. February 29 is included in leap years.

## Tests

Related scenarios in [inventory](../../../../tests/feature/inventory_test.go#L159), [inventory](../../../../tests/feature/inventory_test.go#L630). Exact boundary coverage has not been established.
