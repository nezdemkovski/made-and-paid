# WEB-68 · Template token insertion

[Register](../../README.md) · [Shared / browser](../../frontend.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Replace the selected text and restore the cursor after the token.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[Edit.tsx:74](../../../../resources/js/pages/EmailTemplates/Edit.tsx#L74)

## Formula and rounding

Insert the selected template token in place of the selection. With no starting selection use text length. Restore the caret to start + token length.

## Expected calculation and worked example

In “abcde”, replacing the range from index 1 up to but excluding index 3 with “XYZ” gives “aXYZde” and caret index 4.

## Edge cases

Insert a token when the field has no selection start.

## Tests

Related scenarios: [test](../../../../tests/e2e/tests/settings-navigation.spec.ts#L392).
