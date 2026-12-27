# OPS-26 · Single-use recovery codes

[Register](../../README.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 27 December 2026

## Purpose

Track how many single-use recovery codes remain after setup, use or replacement.

## Legal basis

The batch size and replacement policy are product choices.

## Current implementation

[Setup and regeneration](../../../../identity/twofactor.go), [challenge](../../../../identity/login.go) and Laravel v0.7.0 [recovery code generation and use](https://github.com/laravel/go-framework/blob/v0.7.0/auth/credentials.go).

## Formula and rounding

Laravel issues eight codes when the user confirms setup. A successful redemption removes one matching entry. A failed redemption consumes none. Regeneration replaces the entire set with eight new entries.

## Expected calculation and worked example

Two successful uses leave six of eight codes. Repeating the first code leaves six. Regenerating restores eight.

## Edge cases

Laravel ignores letter case when comparing recovery codes. Concurrent requests can redeem the same code only once. Regeneration invalidates the previous batch.

## Tests

[Replacement](../../../../tests/feature/two_factor_test.go), [Single use](../../../../tests/feature/two_factor_challenge_test.go), [Concurrent redemption](../../../../tests/feature/concurrent_writes_test.go)
