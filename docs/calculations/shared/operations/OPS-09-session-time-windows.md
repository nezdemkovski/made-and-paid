# OPS-09 · Sessions, password confirmation and login challenges

[Register](../../README.md) · [Shared / operations](../../backend.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 27 December 2026

## Purpose

Select active sessions and recent confirmations.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[Sessions](../../../../identity/sessions.go), [password confirmation](../../../../identity/confirm.go), [protected routes](../../../../identity/identity.go), [challenge](../../../../identity/login.go), [account cookie](../../../../models/account.go#L235), [session storage](../../../../bootstrap/sessions.go)

Laravel v0.7.0 checks [confirmation age](https://github.com/laravel/go-framework/blob/v0.7.0/auth/middleware.go#L86) and [challenge expiry](https://github.com/laravel/go-framework/blob/v0.7.0/auth/two_factor.go#L197).

## Formula and rounding

Include sessions whose last activity is at or after the current time minus the configured session lifetime. The account selection cookie lasts 400 × 24 hours.

Within an active session, Laravel accepts password confirmation when its age is at least zero and less than three hours. A pending two-factor login expires ten minutes after the password step. Laravel compares whole Unix seconds for this challenge.

## Expected calculation and worked example

A password confirmed at noon still authorizes a protected request at 14:59:59. At 15:00:00 the user must confirm again.

## Edge cases

A login challenge started at noon expires at 12:10:00. A password entered to start a login does not confirm a later settings change.

## Tests

[Session list](../../../../tests/feature/sessions_test.go), [three-hour confirmation boundary](../../../../tests/feature/password_confirmation_test.go) and [ten-minute challenge boundary](../../../../tests/feature/two_factor_challenge_test.go).
