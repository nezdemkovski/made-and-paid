# DATE-02 · Quote expiration

[Register](../../README.md) · [Shared / schedules](../../operations.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Set a predictable validity period when no expiry was supplied.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[quote](../../../../actions/estimates.go#L154)

## Formula and rounding

A quote expires one month after issue unless an explicit or stored date takes precedence.

## Expected calculation and worked example

A new quote issued on 15 March 2026 defaults to expiry on 15 April 2026.

## Edge cases

Check a stored expiry while editing the issue date.

## Tests

See [estimates](../../../../tests/feature/estimates_test.go) for the related workflow. Coverage of the exact example and boundary above has not been established.
