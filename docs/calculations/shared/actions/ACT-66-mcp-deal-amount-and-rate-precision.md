# ACT-66 · MCP deal amount and rate precision

[Register](../../README.md) · [Shared / actions](../../actions.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Reject unsupported deal precision before calculating the local amount.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[MCPCreateDeal](../../../../actions/mcp_workspace_write.go#L118), [DealForm](../../../../actions/deals.go#L123), [FitsCurrency](../../../../support/money/money.go#L57)

## Formula and rounding

Use the supplied currency or the issuer country’s currency. An entered amount can have at most 12 whole digits and the currency’s number of fractional digits after trimming. A supplied exchange rate must meet the form minimum of 0.000001 and have at most six fractional digits after trimming trailing zeros. Reject excess precision before calling StoreDeal.

## Expected calculation and worked example

EUR 1000.00 at 25.1250000 passes the precision checks and gives CZK 25125.00 for a Czech issuer. EUR 1000.001 fails with DOCUMENT_PRECISION_INVALID.

## Edge cases

A rate of 25.1250001 fails with INVALID_EXCHANGE_RATE. An absent amount skips the amount precision check.

## Tests

Related scenarios in [mcp workspace write](../../../../tests/feature/mcp_workspace_write_test.go#L21). Exact boundary coverage has not been established.
