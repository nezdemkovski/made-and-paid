# OPS-22 · Certificate request timeout

[Register](../../../README.md) · [Operational limits](../../../backend.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Limit a request to the certificate authority.

## Legal basis

This is an operational choice. It does not establish a statutory deadline.

## Current implementation

[caeet.go](../../../../../support/caeet/caeet.go#L131)

## Formula and rounding

Apply a 30-second context timeout bounded by the parent deadline.

## Expected calculation and worked example

A 30-second timeout with 12 seconds left on the parent context allows at most 12 more seconds.

## Edge cases

Polling intervals and token expiry have separate clocks under [SUP-42](SUP-42-eet-timing-boundaries.md).

## Tests

[caeet_test.go](../../../../../support/caeet/caeet_test.go) covers the related workflow. A test of this exact timeout was not established.
