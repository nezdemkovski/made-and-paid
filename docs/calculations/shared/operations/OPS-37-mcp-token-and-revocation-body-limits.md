# OPS-37 · MCP token and revocation body limits

[Register](../../README.md) · [Request and storage limits](../../backend.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 24 December 2026

## Purpose

Bound the request body read by token exchange and revocation.

## Legal basis

This is an application rule.

## Current implementation

[provider.go](../../../../mcpoauth/provider.go)

## Formula and rounding

Both endpoints wrap the request body in a reader limited to 16 × 1,024 bytes. Apply the limit to the transmitted body before decoding individual fields.

## Expected calculation and worked example

A 16,384-byte form fits the reader. A read of byte 16,385 exceeds the cap.

## Edge cases

The token endpoint also rejects a nonempty URL query. Passing the reader limit alone cannot establish a valid grant. Registration and dispatch have separate readers.

## Tests

[mcp_oauth_test.go](../../../../tests/feature/mcp_oauth_test.go)

The OAuth workflow tests cover grants and revocation. A dedicated byte-boundary assertion was not located.
