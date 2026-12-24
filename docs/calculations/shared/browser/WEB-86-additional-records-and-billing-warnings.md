# WEB-86 · Additional records and billing warnings

[Register](../../README.md) · [Shared / browser](../../frontend.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Signal when more documents or billing exceptions need review.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[subject-sections.tsx:74](../../../../resources/js/features/subjects/components/subject-sections.tsx#L74), [subject-sections.tsx:103](../../../../resources/js/features/subjects/components/subject-sections.tsx#L103), [billing-overview.tsx:143](../../../../resources/js/features/settings/components/billing-overview.tsx#L143), [bank-balances-panel.tsx:92](../../../../resources/js/features/dashboard/components/bank-balances-panel.tsx#L92)

## Formula and rounding

Offer more contact documents when the reported count exceeds loaded rows outside full view. Billing review renders whole counts and flags positive locked or other-VAT counts. Bank balance rows alternate colors by index parity, with a separate cash color.

## Expected calculation and worked example

With 12 reported records and six loaded outside full view, show the option to load more.

## Edge cases

Check equal reported and loaded counts and a locked count of zero.

## Tests

Related workflow: [billing.spec.ts](../../../../tests/e2e/tests/billing.spec.ts). Coverage of the exact example and boundary above has not been established.
