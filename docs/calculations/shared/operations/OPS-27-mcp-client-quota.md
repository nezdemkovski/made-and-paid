# OPS-27 · MCP client quota

[Register](../../README.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 24 December 2026 against `8e85d69`

## Purpose

Limit authenticated MCP activity across tokens issued to the same client.

## Legal basis

This is an application limit.

## Current implementation

[resource.go](../../../../mcpoauth/resource.go) · [mcp.go](../../../../routes/mcp.go)

## Formula and rounding

After validating access to at least one company, charge one attempt against a 120-per-minute bucket. A single-company grant uses client ID and membership ID. A multi-company grant uses client ID and user ID. The route also has the independent [dispatch limit](OPS-05-request-rate-buckets.md).

## Expected calculation and worked example

After 120 pings the next request under a second token for the same client and membership receives HTTP 429 within the same window.

## Edge cases

Changing a token does not change the key. A different membership has its own single-company allowance. A multi-company key stays shared even if only one company currently qualifies.

## Tests

[mcp_transport_test.go](../../../../tests/feature/mcp_transport_test.go)

TestMCPQuotaFollowsTheClientAndMembershipAcrossTokens exercises the single-company key and expiry. It does not exercise saturation across multiple companies.
