# OPS-30 · Account and profile name lengths

[Register](../../README.md) · [Request and storage limits](../../backend.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 24 December 2026

## Purpose

Apply consistent server-side name limits across account setup and subsequent changes.

## Legal basis

This is an application rule.

## Current implementation

[company_settings.go](../../../../actions/company_settings.go) · [accounts.go](../../../../handlers/accounts/accounts.go) · [profile.go](../../../../identity/profile.go) · [credentials.go](../../../../identity/credentials.go) · [signup.go](../../../../identity/signup.go) · [ownershipconfirmations.go](../../../../handlers/ownershipconfirmations/ownershipconfirmations.go)

## Formula and rounding

For supplied names, accept up to 255 Unicode code points. Apply this bound separately to each name. The required-field check depends on the workflow.

## Expected calculation and worked example

A 255-character name meets the length cap. A 256th character fails even if the remaining fields are short.

## Edge cases

The ownership confirmation form allows an omitted name. The company profile requires a name. The [browser checks](../browser/WEB-67-name-and-color-limits.md) cover additional fields.

## Tests

[user_profile_test.go](../../../../tests/feature/user_profile_test.go) · [registration_test.go](../../../../tests/feature/registration_test.go)

The combined profile workflow checks rejection before login changes. These tests do not establish every form’s upper endpoint.
