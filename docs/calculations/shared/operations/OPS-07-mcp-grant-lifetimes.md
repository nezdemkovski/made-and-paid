# OPS-07 · MCP grant lifetimes

[Register](../../README.md) · [Shared / operations](../../backend.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Apply offline duration only to eligible companies.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[Consent](../../../../handlers/mcpconsent/consent.go#L37), [code](../../../../mcpoauth/provider.go#L51), [grant and company](../../../../mcpoauth/provider.go#L166), [lifetime](../../../../mcpoauth/clients/registry.go#L23)

## Formula and rounding

Consent holds the pending request for ten minutes and rejects a query above 4,096 bytes. The authorization code lasts two minutes. Grant expiry = now + 15 minutes or 30 days with offline access. Each company uses its own scopes for expiry.

## Expected calculation and worked example

At 10:00 an ordinary grant expires at 10:15. Offline access can last 30 days.

## Edge cases

A company without offline scope retains the shorter duration.

## Tests

Related scenarios: [test](../../../../tests/feature/mcp_companies_test.go#L58).
