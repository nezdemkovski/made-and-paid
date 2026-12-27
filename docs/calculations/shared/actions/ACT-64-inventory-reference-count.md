# ACT-64 · Inventory reference count

[Register](../../README.md) · [Shared / actions](../../actions.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Check every distinct referenced stock item in the target company.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[ValidateMCPInventoryLines](../../../../actions/mcp_forms.go#L211)

## Formula and rounding

MCP inventory validation counts distinct non-null item IDs. With no IDs the check succeeds immediately. Otherwise the caller must be able to view the invoices section and the company’s matching item count must equal that distinct count. Repeated lines for one item contribute one.

## Expected calculation and worked example

Line references 4, 4 and 7 require two matching company items.

## Edge cases

A null reference adds nothing to the count.

## Tests

[Cross-company stock reference](../../../../tests/feature/mcp_expense_write_test.go#L78) checks that a foreign item returns `INVENTORY_ITEM_NOT_FOUND`. Duplicate IDs are checked by reading the map construction.
