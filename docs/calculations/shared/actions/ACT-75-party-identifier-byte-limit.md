# ACT-75 · Party identifier byte limit

[Register](../../README.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 24 December 2026 against `8e85d69`

## Purpose

Validate the size and multiplicity of identifiers supplied for a party.

## Legal basis

This is an application limit.

## Current implementation

[identities.go](../../../../actions/identities.go)

## Formula and rounding

For each code the validator compares the original byte length with 255. Count a type as used only when its trimmed code is nonempty. Reject another populated code of the same type.

## Expected calculation and worked example

A code containing 128 copies of é has 128 code points and 256 UTF-8 bytes. It fails the byte check.

## Edge cases

The error message refers to characters, although the check measures bytes. Whitespace contributes to length even when the code does not occupy a type. Country-specific type checks still apply.

## Tests

[api_contacts_test.go](../../../../tests/feature/api_contacts_test.go)

TestContactIdentitiesAreTypedByTheContactsCountry covers typing. The byte and character distinction needs a dedicated assertion.
