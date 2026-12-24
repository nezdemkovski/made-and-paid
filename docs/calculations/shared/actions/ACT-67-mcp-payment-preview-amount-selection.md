# ACT-67 · MCP payment preview amount selection

[Register](../../README.md) · [Shared / actions](../../actions.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Show the signed payment and bank and local amounts before recording an invoice payment.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[paymentForm](../../../../actions/mcp_delivery.go#L37), [MCPInvoicePaymentPreview](../../../../actions/mcp_delivery.go#L46)

## Formula and rounding

Require exactly one of an explicit amount or the outstanding flag, a positive bank account ID and a nonblank payment date. Use the outstanding balance when selected. Compare the chosen amount’s sign with the remaining balance before shared conversion. Missing converted bank and local amounts each fall back to the document amount.

## Expected calculation and worked example

For an eligible EUR invoice with EUR 45 remaining, a EUR bank and a EUR issuer, selecting outstanding gives 45 in all three fields. Supplying an amount as well fails.

## Edge cases

A negative explicit amount against a positive balance fails the preview sign check. The preview does not save a payment.

## Tests

Related scenarios in [mcp writes](../../../../tests/feature/mcp_writes_test.go#L53). Exact boundary coverage has not been established.
