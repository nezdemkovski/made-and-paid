# WEB-71 · Contact initials and colors

[Register](../../README.md) · [Shared / browser](../../frontend.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Give each contact a repeatable visual identifier.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[initials.tsx:6](../../../../resources/js/components/common/initials.tsx#L6), [initials.tsx:18](../../../../resources/js/components/common/initials.tsx#L18), [Index.tsx:31](../../../../resources/js/pages/Contacts/Index.tsx#L31)

## Formula and rounding

Use uppercase first characters of the first two words. Pick one of four colors from the sum of first UTF-16 code units per code point modulo four. Contact groups use the first trimmed uppercase letter or #.

## Expected calculation and worked example

“A B” gives initials AB. The code-unit sum 65 + 32 + 66 = 163 selects palette index 3.

## Edge cases

Check a whitespace-only name and a supplementary character.

## Tests

Related workflow: [contacts.spec.ts](../../../../tests/e2e/tests/contacts.spec.ts). Coverage of the exact example and boundary above has not been established.
