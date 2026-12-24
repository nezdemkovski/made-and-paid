# OPS-25 · Authenticator time window

[Register](../../README.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 24 December 2026

## Purpose

Allow a small difference between the server clock and the authenticator clock.

## Legal basis

[RFC 6238 §§4–5](https://www.rfc-editor.org/rfc/rfc6238.html#section-4.2) describes time steps. The accepted clock difference is a product setting.

## Current implementation

[Time window](../../../../identity/totp/totp.go), [Setup confirmation](../../../../identity/twofactor.go)

## Formula and rounding

Divide Unix seconds by 30 and take the integer part. Check the six-digit value for the previous, current and next step.

## Expected calculation and worked example

At Unix second 90 the current step is 3. Steps 2, 3 and 4 are in the window.

## Edge cases

The window advances at each 30-second boundary. A value with the wrong length fails before comparison.

## Tests

[Time vectors and clock skew](../../../../identity/totp/totp_test.go)
