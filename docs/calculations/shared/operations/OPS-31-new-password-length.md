# OPS-31 · New password length

[Register](../../README.md) · [Request and storage limits](../../backend.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 24 December 2026

## Purpose

Apply the same minimum length when choosing a new password through different workflows.

## Legal basis

This is an application rule.

## Current implementation

[identity.go](../../../../identity/identity.go) · [signup.go](../../../../identity/signup.go) · [reset.go](../../../../identity/reset.go) · [credentials.go](../../../../identity/credentials.go) · [ownershipconfirmations.go](../../../../handlers/ownershipconfirmations/ownershipconfirmations.go)

## Formula and rounding

Compare the number of characters in the new password with the configured minimum of ten. Apply the password validation rule separately.

## Expected calculation and worked example

A candidate with nine characters fails the minimum. A candidate with ten passes the length test.

## Edge cases

Registration and reset require a new password. Changing an email address can leave the new password unset. The current password has its own check.

## Tests

[password_reset_test.go](../../../../tests/feature/password_reset_test.go) · [credentials_test.go](../../../../tests/feature/credentials_test.go)

TestTheNewPasswordMustBeLong covers a short reset candidate. The credential tests check changes within an authenticated session.
