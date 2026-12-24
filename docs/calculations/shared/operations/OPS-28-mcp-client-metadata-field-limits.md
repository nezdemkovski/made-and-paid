# OPS-28 · MCP client metadata field limits

[Register](../../README.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 24 December 2026 against `8e85d69`

## Purpose

Distinguish field validation from the [request and response byte limits](OPS-08-client-metadata-bounds.md).

## Legal basis

This is an application limit.

## Current implementation

[registration.go](../../../../mcpoauth/clients/registration.go)

## Formula and rounding

The metadata parser rejects input above 32 KiB. The registration endpoint applies its own 16 KiB limit first. Accept at most ten distinct redirect URIs, each at most 2,048 bytes. Use the first redirect hostname when the client name is empty. Limit the resulting name to 128 UTF-8 bytes.

## Expected calculation and worked example

A name containing 64 copies of é uses 128 bytes. A 65th copy exceeds the limit.

## Edge cases

A blank name after trimming, forbidden control characters or a repeated URI fails independently of length. Redirect validation also applies. For dynamic client lookup, IDs above 128 bytes bypass the database lookup and go through the configured registry.

## Tests

[mcp_registration_test.go](../../../../tests/feature/mcp_registration_test.go) · [mcp_documents_client_test.go](../../../../tests/feature/mcp_documents_client_test.go)

These workflows cover invalid metadata and client identity. They do not prove all byte boundaries.
