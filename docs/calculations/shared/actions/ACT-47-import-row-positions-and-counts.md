# ACT-47 · Import row positions and counts

[Register](../../README.md) · [Shared / actions](../../actions.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Report source row numbers and separate inserts from updates.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[contacts](../../../../actions/contact_exchange.go#L132), [inventory numbers](../../../../actions/inventory_exchange.go#L135), [inventory rows](../../../../actions/inventory_exchange.go#L225), [saveInventoryRows](../../../../actions/inventory_exchange.go#L272)

## Formula and rounding

Inventory numbers strip whitespace and replace only the first comma with a decimal point. Contact and inventory imports report data row index + 2 to account for the header and zero-based indexing. Contact success counts input records. Inventory increments updated for matched SKUs and created for new rows, separately from any stock adjustment.

## Expected calculation and worked example

Input index 0 is spreadsheet row 2. One existing SKU and two new ones yield one update and two creations.

## Edge cases

A stock adjustment must not add another creation.

## Tests

See [contact csv](../../../../tests/feature/contact_csv_test.go) for the related workflow. Coverage of the exact example and boundary above has not been established.
