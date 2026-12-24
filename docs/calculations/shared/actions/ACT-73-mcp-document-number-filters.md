# ACT-73 · MCP document number filters

[Register](../../README.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 24 December 2026 against `8e85d69`

## Purpose

Constrain exact invoice and expense number searches before running the query.

## Legal basis

This is an application limit.

## Current implementation

[mcp_invoices.go](../../../../actions/mcp_invoices.go) · [mcp_spend.go](../../../../actions/mcp_spend.go)

## Formula and rounding

An empty number skips filtering. Otherwise count Unicode code points in the supplied string. Reject a NUL or a count above 50. Match the accepted number by equality.

## Expected calculation and worked example

Fifty copies of č count as 50 even though the UTF-8 representation occupies 100 bytes. A further digit fails.

## Edge cases

The invoice and expense handlers report distinct validation errors. The test is independent of page size.

## Tests

[mcp_test.go](../../../../tests/feature/mcp_test.go) · [mcp_spend_test.go](../../../../tests/feature/mcp_spend_test.go)

Related invoice and expense reads cover filtering. The multibyte boundary needs a dedicated test.
