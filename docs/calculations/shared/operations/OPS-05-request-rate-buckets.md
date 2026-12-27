# OPS-05 · Login and request rate limits

[Register](../../README.md) · [Shared / operations](../../backend.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 27 December 2026

## Purpose

Apply separate request budgets to different routes.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[Login and challenge](../../../../identity/login.go), [identity routes](../../../../identity/identity.go), [API limits](../../../../routes/api.go), [public route groups](../../../../routes/web_public.go), [MCP](../../../../routes/mcp.go)

Laravel v0.7.0 defines the [login key](https://github.com/laravel/go-framework/blob/v0.7.0/auth/guard.go), [two-factor limits](https://github.com/laravel/go-framework/blob/v0.7.0/auth/two_factor.go) and [refill interval](https://github.com/laravel/go-framework/blob/v0.7.0/rate/rate.go).

## Formula and rounding

Each bucket starts with its full allowance. A limit of N attempts per minute restores one attempt every 60 ÷ N seconds.

Laravel allows five password attempts per minute per normalized email and client network. It groups IPv4 addresses individually and IPv6 addresses by /64. A valid password clears that bucket even when the user still needs a second factor.

Two-factor setup and login each allow five code attempts per minute per user. A successful code clears the corresponding bucket. Restarting login keeps the challenge count.

API token requests allow 10 per minute and authenticated calls allow 400. MCP consent allows 60 per minute. Registration, token exchange and revocation each allow 10. Dispatch allows 400.

Public invoices, estimates and feeds share a 60-per-minute bucket. Invitations and ownership transfers share a separate 60-per-minute bucket.

## Expected calculation and worked example

Five simultaneous failed password checks at noon leave no capacity. Another check at 12:00:11 is too early. At 12:00:12 one attempt is available.

## Edge cases

A refused attempt leaves the refill time unchanged. Token exchange and API dispatch have separate budgets.

## Tests

[Login throttling](../../../../tests/feature/login_test.go), [challenge throttling](../../../../tests/feature/two_factor_challenge_test.go), [public invoice throttling](../../../../tests/feature/public_invoices_test.go) and [API access](../../../../tests/feature/api_test.go).
