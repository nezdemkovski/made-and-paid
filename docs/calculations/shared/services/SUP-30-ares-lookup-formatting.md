# SUP-30 · ARES lookup formatting

[Register](../../README.md) · [Shared / services](../../support.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Normalize company identifiers and postal codes for registry lookup and display.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[SearchRegistry](../../../../actions/contacts.go#L84), [ares.go](../../../../support/registries/ares/ares.go#L56), [ares.go](../../../../support/registries/ares/ares.go#L76), [ares.go](../../../../support/registries/ares/ares.go#L181)

## Formula and rounding

The application skips empty queries and those over 100 UTF-8 bytes before selecting a registry. Fifty repetitions of č fit in 100 bytes. One more raises the length to 102 and yields no suggestions.

ARES search skips queries shorter than two characters and asks for ten matches. After stripping spaces, six to eight digits become an eight-digit company ID padded on the left. Five-digit postcodes get a space after the third digit.

## Expected calculation and worked example

An identifier entered as 123 456 becomes 00123456. Postal code 11000 displays as 110 00.

## Edge cases

Check that a single-character search returns no suggestions.

## Tests

Related workflow: [registries_test.go](../../../../tests/feature/registries_test.go#L82). Coverage of the exact example and boundary above has not been established.
