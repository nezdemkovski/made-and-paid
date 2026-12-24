# OPS-05 · Request rate buckets

[Register](../../README.md) · [Shared / operations](../../backend.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Apply separate request budgets to different routes.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[API limits](../../../../routes/api.go#L18), [public route groups](../../../../routes/web_public.go#L23), [MCP](../../../../routes/mcp.go#L26)

## Formula and rounding

API token requests use a 10 per minute bucket and authenticated API calls use 400. MCP consent uses 60, registration, token and revocation each use 10 and dispatch uses 400 in separate buckets.

Public invoices, estimates and feeds share a 60-per-minute bucket. Invitations and ownership transfers use a separate 60-per-minute bucket.

## Expected calculation and worked example

Ten token requests use the full token allowance for a minute.

## Edge cases

Token traffic has its own bucket separate from API dispatch.

## Tests

[Public invoice throttling](../../../../tests/feature/public_invoices_test.go#L174) checks that after 60 views both the page and PDF return HTTP 429 for the same IP while a different IP can view the page.

Related workflow: [api_test.go](../../../../tests/feature/api_test.go). Coverage of the exact example and boundary above has not been established.
