# REP-55 · MCP stock movement precision

[Register](../../README.md) · [Shared / inventory](../../reports.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Check the precision and currency of stock movements entered through the assistant.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[MCPRecordInventoryMove](../../../../actions/mcp_workspace_write_inventory.go#L71), [quantity](../../../../actions/inventory_moves.go#L81)

## Formula and rounding

Require a unit price and a currency. For issuer currency, reject a separate native price. After form validation, trim trailing fractional zeros from quantity and reject a scale above three with INVALID_MOVEMENT_QUANTITY. Accepted quantities pass to the standard movement writer without rounding here.

## Expected calculation and worked example

For a EUR issuer, a EUR receipt priced at 8 with quantity 1.2300 and no native price passes this check. Changing only quantity to 1.2301 triggers INVALID_MOVEMENT_QUANTITY.

## Edge cases

A local movement with a native price fails before the scale check. A foreign movement still needs both prices in the shared writer.

## Tests

Related scenarios in [mcp workspace write](../../../../tests/feature/mcp_workspace_write_test.go#L54). Exact boundary coverage has not been established.
