# OPS-25 · Authenticator time window and replay protection

[Register](../../README.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 27 December 2026

## Purpose

Allow a small difference between the server clock and the authenticator clock.

## Legal basis

[RFC 6238 §4.2](https://www.rfc-editor.org/rfc/rfc6238.html#section-4.2) defines the time step. [Section 5.2](https://www.rfc-editor.org/rfc/rfc6238.html#section-5.2) requires single use. Laravel chooses the [clock tolerance](https://www.rfc-editor.org/rfc/rfc6238.html#section-6).

## Current implementation

[Setup confirmation](../../../../identity/twofactor.go), [login challenge](../../../../identity/login.go) and Laravel v0.7.0 [time steps and replay checks](https://github.com/laravel/go-framework/blob/v0.7.0/auth/credentials.go).

## Formula and rounding

Divide Unix seconds by 30 and round down. Laravel checks the six-digit code for the previous, current and next steps. A match must be later than the last accepted step.

## Expected calculation and worked example

At Unix second 89 the current step is 2. At second 90 the window covers steps 2, 3 and 4. If setup already used step 3, only step 4 can succeed in that window.

## Edge cases

Confirming setup consumes the matching step. If a fast device supplies the next step, the user must wait for a later code or use a recovery code.

## Tests

[Challenge and replay](../../../../tests/feature/two_factor_challenge_test.go) and [browser setup with clock skew](../../../../tests/e2e/tests/two-factor.spec.ts).
