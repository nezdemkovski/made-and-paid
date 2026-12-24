# WEB-50 · Settings search normalization

[Register](../../README.md) · [Shared / browser](../../frontend.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Make labels searchable across accents and punctuation.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[settings-directory.tsx:57](../../../../resources/js/features/settings/components/settings-directory.tsx#L57), [settings-directory.tsx:89](../../../../resources/js/features/settings/components/settings-directory.tsx#L89), [normalized.ts:1](../../../../resources/js/lib/normalized.ts#L1)

## Formula and rounding

Search normalization lowercases, decomposes and removes marks, collapses e-mail to email and replaces punctuation runs with spaces. Remove empty filtered groups. Arrow navigation looks up adjacent visible links by index.

## Expected calculation and worked example

“É-mail” normalizes to “email”. A group with no matching links disappears.

## Edge cases

Navigate with arrows when filtering leaves only one link.

## Tests

Related scenarios: [test](../../../../tests/e2e/tests/settings-navigation.spec.ts#L239).
