# ACT-61 · Offline access removal

[Register](../../README.md) · [Shared / actions](../../actions.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Shorten access without extending an earlier deadline.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[scope update](../../../../actions/connected_apps.go#L162), [lifetime](../../../../mcpoauth/clients/registry.go#L23), [cleanup](../../../../actions/connected_apps.go#L108)

## Formula and rounding

Removing offline scope shortens company access to the earlier of existing expiry and now plus 15 minutes. Sweep expired grants and challenges at expiry, clear expired reviews and remove clients aged at least 90 days without a grant.

## Expected calculation and worked example

Removing offline access at noon from a grant ending tomorrow changes the deadline to 12:15.

## Edge cases

A prior 12:05 expiry remains 12:05.

## Tests

See [mcp companies](../../../../tests/feature/mcp_companies_test.go) for the related workflow. Coverage of the exact example and boundary above has not been established.
