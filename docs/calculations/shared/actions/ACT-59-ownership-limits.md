# ACT-59 · Ownership limits

[Register](../../README.md) · [Shared / actions](../../actions.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Cap owned companies and expire incomplete transfers.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[checkOwnershipLimit](../../../../actions/accounts.go#L81), [transfer](../../../../actions/ownership.go#L81), [expiry](../../../../actions/ownership.go#L147)

## Formula and rounding

Count owner memberships per user across companies. The ownership limit check refuses another at five. An incomplete ownership transfer expires at creation plus 24 hours, including the boundary.

## Expected calculation and worked example

A user already owning five companies cannot add a sixth.

## Edge cases

A transfer reaches expiry exactly 24 hours after creation.

## Tests

See [ownership](../../../../tests/feature/ownership_test.go) for the related workflow. Coverage of the exact example and boundary above has not been established.
