# WEB-24 · Payment term controls

[Register](../../README.md) · [Shared / browser](../../frontend.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Distinguish inherited terms from explicit day counts.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[Documents.tsx:139](../../../../resources/js/pages/Settings/Documents.tsx#L139), [invoice-form.tsx:430](../../../../resources/js/features/invoices/components/invoice-form.tsx#L430), [subject-form.tsx:264](../../../../resources/js/features/subjects/components/subject-form.tsx#L264), [recurring-expense-form.tsx:306](../../../../resources/js/features/expenses/components/recurring-expense-form.tsx#L306)

## Formula and rounding

Document default custom due days allow 0–365. Selecting invoice days clears the explicit date. Blank contact terms inherit via null. Clamp entered contact or recurring expense days to at least zero.

## Expected calculation and worked example

A contact term of −4 is clamped to 0. Clearing it restores null for inheritance.

## Edge cases

Choose invoice days after setting an explicit date.

## Tests

Related workflow: [invoices.spec.ts](../../../../tests/e2e/tests/invoices.spec.ts). Coverage of the exact example and boundary above has not been established.
