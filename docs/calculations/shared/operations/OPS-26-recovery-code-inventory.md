# OPS-26 · Recovery code inventory

[Register](../../README.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 24 December 2026

## Purpose

Track how many single-use recovery codes remain after setup, use or replacement.

## Legal basis

The batch size and replacement policy are product choices.

## Current implementation

[NewCodes and Redeem](../../../../identity/internal/recovery/recovery.go), [Regeneration](../../../../identity/twofactor.go)

## Formula and rounding

Generate ten codes per batch. A successful redemption removes one matching entry. A failed redemption consumes none. Regeneration replaces the entire set with ten new entries.

## Expected calculation and worked example

Starting with ten, two successful uses leave eight. Repeating the first code leaves eight. Regenerating restores ten.

## Edge cases

Concurrent requests using the same code must consume it only once. Codes from the previous batch cease to work.

## Tests

[Replacement](../../../../tests/feature/two_factor_test.go), [Single use](../../../../tests/feature/two_factor_challenge_test.go), [Concurrent redemption](../../../../tests/feature/concurrent_writes_test.go)
