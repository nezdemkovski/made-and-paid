# WEB-14 · Invoice line detail

[Register](../../README.md) · [Shared / browser](../../frontend.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 24 December 2026

## Purpose

Show quantity and unit information when it adds meaning.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[Exact decimal predicates](../../../../resources/js/lib/amount.ts) · [Show.tsx:157](../../../../resources/js/pages/Invoices/Show.tsx#L157), [Show.tsx:604](../../../../resources/js/pages/Invoices/Show.tsx#L604), [Show.tsx:89](../../../../resources/js/pages/PublicEstimates/Show.tsx#L89), [delivery-note.tsx:112](../../../../resources/js/features/printouts/components/delivery-note.tsx#L112), [Show.tsx:325](../../../../resources/js/pages/Expenses/Show.tsx#L325), [Show.tsx:198](../../../../resources/js/pages/Generators/Show.tsx#L198)

## Formula and rounding

Invoice detail expands for a VAT payer or any non-unit quantity or named unit. Use up to three places for quantities and five for net unit prices where shown. Delivery notes use the document locale.

## Expected calculation and worked example

A nonpayer’s line for 2 units expands the detail view even without a named unit.

## Edge cases

Try a quantity of 1 with a named unit.

## Tests

Related workflow: [invoices.spec.ts](../../../../tests/e2e/tests/invoices.spec.ts). Coverage of the exact example and boundary above has not been established.
