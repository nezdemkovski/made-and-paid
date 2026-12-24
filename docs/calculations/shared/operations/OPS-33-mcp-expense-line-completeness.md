# OPS-33 · MCP expense line completeness

[Register](../../README.md) · [Request and storage limits](../../backend.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 24 December 2026

## Purpose

Prevent an expense request from silently dropping a supplied line.

## Legal basis

This is an application rule.

## Current implementation

[mcp_expense_write.go](../../../../actions/mcp_expense_write.go) · [documents.go](../../../../support/documents/documents.go)

## Formula and rounding

Require a nonempty list and equality between the original count and the count after [line cleaning](../documents/DOC-10-billable-and-free-lines.md) with VAT enabled. A line with an empty name and zero unit price is removed by cleaning. Reject the entire request if either count condition fails.

## Expected calculation and worked example

A list with one named service and one empty zero-price line has original count two and cleaned count one. Validation fails with EXPENSE_LINES_REQUIRED.

## Edge cases

A named free item survives this count check. Inventory access and item ownership still require validation.

## Tests

[mcp_expense_write_test.go](../../../../tests/feature/mcp_expense_write_test.go)

The MCP expense workflow exercises preview, payment and rejection. A direct count assertion for the mixed two-line example is not established.
