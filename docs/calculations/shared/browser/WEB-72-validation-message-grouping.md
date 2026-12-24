# WEB-72 · Validation message grouping

[Register](../../README.md) · [Shared / browser](../../frontend.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Show distinct errors against human-readable item numbers.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[validation.ts:213](../../../../resources/js/lib/validation.ts#L213), [validation.ts:243](../../../../resources/js/lib/validation.ts#L243), [field.tsx:215](../../../../resources/js/components/ui/field.tsx#L215), [lines-editor.tsx:347](../../../../resources/js/features/invoices/components/lines-editor.tsx#L347)

## Formula and rounding

Prefer validation patterns with greater total literal length. Display item positions as numeric index + 1. Deduplicate field errors by message and switch to a list above one unique error.

## Expected calculation and worked example

Two identical errors on index 0 produce one message for item 1.

## Edge cases

Add a second distinct error and check the switch to a list.

## Tests

Related scenarios: [test](../../../../tests/e2e/tests/document-accessibility.spec.ts#L67).
