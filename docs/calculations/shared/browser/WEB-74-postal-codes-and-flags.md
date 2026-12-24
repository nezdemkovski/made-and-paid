# WEB-74 · Postal codes and flags

[Register](../../README.md) · [Shared / browser](../../frontend.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Apply localized postal spacing and country markers.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[format.ts:208](../../../../resources/js/lib/format.ts#L208), [flag.ts:1](../../../../resources/js/lib/flag.ts#L1), [labels.ts:41](../../../../resources/js/lib/labels.ts#L41), [country-select.tsx:9](../../../../resources/js/components/common/country-select.tsx#L9)

## Formula and rounding

For an exact all-digit postcode length, insert a space at the configured split. Map each of two uppercase letters to a regional indicator by adding 0x1F1A5 to its character code. Sort remaining localized names after preferred entries.

## Expected calculation and worked example

For five digits with a split after three, “12345” becomes “123 45”. CZ maps to 🇨🇿.

## Edge cases

Leave a postcode unchanged if one character is a letter.

## Tests

Related workflow: [subjects.spec.ts](../../../../tests/e2e/tests/subjects.spec.ts). Coverage of the exact example and boundary above has not been established.
