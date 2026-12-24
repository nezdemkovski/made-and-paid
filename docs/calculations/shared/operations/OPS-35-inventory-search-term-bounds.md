# OPS-35 · Inventory search term bounds

[Register](../../README.md) · [Request and storage limits](../../backend.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 24 December 2026

## Purpose

Determine when an inventory search filters the list or fails validation.

## Legal basis

This is an application rule.

## Current implementation

[inventory.go](../../../../actions/inventory.go) · [inventory_api.go](../../../../actions/inventory_api.go) · [mcp_sales_inventory.go](../../../../actions/mcp_sales_inventory.go)

## Formula and rounding

Trim whitespace on both paths. The inventory list applies a text filter from two Unicode code points onward. MCP filters a nonblank query from one code point onward, rejecting NUL and lengths above 255. Both match name, SKU or article number.

## Expected calculation and worked example

The single letter č occupies two UTF-8 bytes but only one code point. It leaves the inventory list unfiltered by text and activates the MCP text filter.

## Edge cases

A blank MCP query skips filtering. The inventory list has separate status and archive filters. MCP lists active items only.

## Tests

[api_inventory_test.go](../../../../tests/feature/api_inventory_test.go) · [mcp_sales_test.go](../../../../tests/feature/mcp_sales_test.go)

The workflows exercise filtering and movement access. They do not directly compare the one-character boundary across interfaces.
