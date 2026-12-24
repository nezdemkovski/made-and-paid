# UI-205 · Bank account icon palette

[Register](../../README.md) · [Browser and templates](../../frontend.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 24 December 2026 at `8e85d69`

## Purpose

Keep the icon color tied to a saved bank account when the visible list is reordered.

## Legal basis

This is a product rule for the user interface.

## Current implementation

[Palette and icon](../../../../resources/js/pages/BankAccounts/Index.tsx#L72) · [Editor](../../../../resources/js/pages/BankAccounts/Index.tsx#L136) · [List](../../../../resources/js/pages/BankAccounts/Index.tsx#L301)

## Formula and rounding

For a positive account ID, subtract one and take the remainder modulo the palette length. Index the four entries in mint, lilac, peach and gold order.

## Expected calculation and worked example

ID 4 selects gold at index 3. ID 5 wraps to mint at index 0. Both retain their colors if ID 1 is hidden.

## Edge cases

An unsaved account uses the default payments artwork. The balance panel has a separate [row-based rule](WEB-86-additional-records-and-billing-warnings.md).

## Tests

[Bank account settings](../../../../tests/e2e/tests/bank-settings.spec.ts#L167) exercises list changes. It does not assert palette indices.
