# WEB-15 · Tax and rounding visibility

[Register](../../README.md) · [Shared / browser](../../frontend.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 24 December 2026

## Purpose

Show relevant tax information and suppress empty adjustments.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[Exact decimal predicates](../../../../resources/js/lib/amount.ts) · [invoice-row.tsx:83](../../../../resources/js/features/invoices/components/invoice-row.tsx#L83), [Show.tsx:44](../../../../resources/js/pages/ExpenseGenerators/Show.tsx#L44), [Show.tsx:91](../../../../resources/js/pages/Expenses/Show.tsx#L91), [invoice-form.tsx:856](../../../../resources/js/features/invoices/components/invoice-form.tsx#L856), [Show.tsx:282](../../../../resources/js/pages/Estimates/Show.tsx#L282), [Show.tsx:644](../../../../resources/js/pages/Invoices/Show.tsx#L644)

## Formula and rounding

Invoice lists show a separate subtotal when the invoice currency matches the local currency and total VAT is nonzero. Expense and expense-template details test for any nonzero rate. Hide zero rounding adjustments on invoices and estimates.

## Expected calculation and worked example

A local-currency row with VAT 21 shows a separate subtotal. A rounding adjustment of 0 stays hidden.

## Edge cases

Check a nonzero rate on an expense with zero tax amount.

## Tests

Related workflow: [invoice-list.spec.ts](../../../../tests/e2e/tests/invoice-list.spec.ts). Coverage of the exact example and boundary above has not been established.
