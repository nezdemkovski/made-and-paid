# WEB-06 · Invalid line editors

[Register](../../README.md) · [Shared / browser](../../frontend.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 24 December 2026

## Purpose

Prevent saving while any line contains invalid numeric text.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[Exact decimal predicates](../../../../resources/js/lib/amount.ts) · [lines-editor.tsx:54](../../../../resources/js/features/invoices/components/lines-editor.tsx#L54), [editor-guard.ts:11](../../../../resources/js/components/common/editor-guard.ts#L11), [document-form.tsx:20](../../../../resources/js/components/common/document-form.tsx#L20)

## Formula and rounding

Line inputs show zero as blank when idle. Clearing sends zero. Invalid nonempty text sets custom validity and aria-invalid. Each blocking editor increments a shared count and decrements it on cleanup. Any positive count blocks save.

## Expected calculation and worked example

Two invalid fields give a blocking count of 2. Fixing one leaves 1 and save stays blocked.

## Edge cases

Remove the remaining invalid row and verify cleanup.

## Tests

Related scenarios: [test](../../../../tests/e2e/tests/document-accessibility.spec.ts#L67).
