# OPS-08 · Client metadata bounds

[Register](../../README.md) · [Shared / operations](../../backend.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Limit metadata lookup and registration payloads.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[Fetch](../../../../mcpoauth/clients/fetch.go#L20), [read](../../../../mcpoauth/clients/fetch.go#L122), [registration](../../../../mcpoauth/register.go#L1)

## Formula and rounding

Client metadata fetch limits are 255 URL bytes, 32 KiB content, 16 KiB headers and three seconds. The body reader permits one extra byte to detect overflow. Registration has a separate 16 KiB bound.

## Expected calculation and worked example

A 32,768-byte response fits the metadata content bound.

## Edge cases

The extra byte used for detection is not part of the allowance.

## Tests

Related workflow: [mcp_registration_test.go](../../../../tests/feature/mcp_registration_test.go). Coverage of the exact example and boundary above has not been established.
