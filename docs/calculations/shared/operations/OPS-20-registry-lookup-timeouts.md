# OPS-20 · Registry lookup timeouts

[Register](../../README.md) · [Operational limits](../../backend.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Limit waiting for external company or VAT information.

## Legal basis

This is an operational choice. It does not establish a statutory deadline.

## Current implementation

[ares.go](../../../../support/registries/ares/ares.go#L73), [vies.go](../../../../support/registries/vies.go#L37)

## Formula and rounding

ARES and VIES each configure an eight-second HTTP request timeout.

## Expected calculation and worked example

A lookup starting at 09:00:02 reaches the configured timeout at 09:00:10.

## Edge cases

A timeout supplies no evidence about the validity of an identifier.

## Tests

[registries_test.go](../../../../tests/feature/registries_test.go) covers the related workflow. A test of this exact timeout was not established.
